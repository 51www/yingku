package quark

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var reQuarkShareID = regexp.MustCompile(`/s/([A-Za-z0-9]+)`)
var reFolderUnsafe = regexp.MustCompile(`[\\/:*?"<>|\r\n]+`)

// ShareTransferResult reports where a share was saved.
type ShareTransferResult struct {
	ShareTitle string   `json:"shareTitle"`
	FolderID   string   `json:"folderId"`
	FolderPath string   `json:"folderPath"`
	SavedFIDs  []string `json:"savedFids"`
	TaskID     string   `json:"taskId"`
}

type shareItem struct {
	FID           string `json:"fid"`
	FileName      string `json:"file_name"`
	Size          int64  `json:"size"`
	Dir           bool   `json:"dir"`
	FileType      int    `json:"file_type"`
	ShareFidToken string `json:"share_fid_token"`
}

func parseQuarkShareURL(rawURL, passcode string) (string, string, error) {
	rawURL = strings.TrimSpace(rawURL)
	m := reQuarkShareID.FindStringSubmatch(rawURL)
	if len(m) < 2 {
		return "", "", errors.New("无法识别夸克分享链接")
	}
	if strings.TrimSpace(passcode) == "" {
		if u, err := url.Parse(rawURL); err == nil {
			passcode = u.Query().Get("pwd")
		}
	}
	return m[1], strings.TrimSpace(passcode), nil
}

func sanitizeShareFolderName(value string) string {
	name := strings.TrimSpace(reFolderUnsafe.ReplaceAllString(value, " "))
	name = strings.Join(strings.Fields(name), " ")
	runes := []rune(name)
	if len(runes) > 60 {
		name = string(runes[:60])
	}
	if name == "" {
		name = "未命名资源"
	}
	return name
}

func (d *Driver) shareToken(ctx context.Context, pwdID, passcode string) (string, string, error) {
	var out struct {
		Data struct {
			Stoken string `json:"stoken"`
			Title  string `json:"title"`
		} `json:"data"`
	}
	body := map[string]any{"pwd_id": pwdID, "passcode": passcode}
	if err := d.request(ctx, "/share/sharepage/token", http.MethodPost, nil, body, &out); err != nil {
		return "", "", fmt.Errorf("夸克分享令牌: %w", err)
	}
	if strings.TrimSpace(out.Data.Stoken) == "" {
		return "", "", errors.New("夸克分享令牌为空")
	}
	return out.Data.Stoken, out.Data.Title, nil
}

func (d *Driver) shareRootItems(ctx context.Context, pwdID, stoken string) ([]shareItem, error) {
	var items []shareItem
	for page := 1; page <= 20; page++ {
		q := map[string]string{
			"pwd_id": pwdID, "stoken": stoken, "pdir_fid": "0", "force": "0",
			"_page": strconv.Itoa(page), "_size": "50", "_fetch_banner": "0",
			"_fetch_share": "0", "_fetch_total": "1", "_sort": "file_type:asc,file_name:asc",
			"ver": "2", "fetch_share_full_path": "0",
		}
		var out struct {
			Data struct {
				List []shareItem `json:"list"`
			} `json:"data"`
			Metadata struct {
				Total int `json:"_total"`
			} `json:"metadata"`
		}
		if err := d.request(ctx, "/share/sharepage/detail", http.MethodGet, q, nil, &out); err != nil {
			return nil, fmt.Errorf("读取夸克分享目录: %w", err)
		}
		items = append(items, out.Data.List...)
		if len(out.Data.List) < 50 || (out.Metadata.Total > 0 && len(items) >= out.Metadata.Total) {
			break
		}
	}
	return items, nil
}

func (d *Driver) saveShareBatch(ctx context.Context, pwdID, stoken, folderID string, items []shareItem) (string, []string, error) {
	fids := make([]string, 0, len(items))
	tokens := make([]string, 0, len(items))
	for _, it := range items {
		fids = append(fids, it.FID)
		tokens = append(tokens, it.ShareFidToken)
	}
	q := map[string]string{
		"uc_param_str": "", "app": "clouddrive",
		"__dt": strconv.FormatInt(1200+time.Now().UnixNano()%4000, 10),
		"__t":  strconv.FormatInt(time.Now().UnixMilli(), 10),
	}
	body := map[string]any{
		"fid_list": fids, "fid_token_list": tokens, "to_pdir_fid": folderID,
		"pwd_id": pwdID, "stoken": stoken, "pdir_fid": "0", "scene": "link",
	}
	var out struct {
		Data struct {
			TaskID string `json:"task_id"`
		} `json:"data"`
	}
	if err := d.request(ctx, "/share/sharepage/save", http.MethodPost, q, body, &out); err != nil {
		return "", nil, fmt.Errorf("夸克转存提交: %w", err)
	}
	if strings.TrimSpace(out.Data.TaskID) == "" {
		return "", nil, errors.New("夸克转存未返回 task_id")
	}
	saved, err := d.waitShareSaveTask(ctx, out.Data.TaskID)
	if err != nil {
		return "", nil, err
	}
	return out.Data.TaskID, saved, nil
}

func (d *Driver) waitShareSaveTask(ctx context.Context, taskID string) ([]string, error) {
	for attempt := 0; attempt < 40; attempt++ {
		q := map[string]string{
			"uc_param_str": "", "task_id": taskID, "retry_index": strconv.Itoa(attempt),
			"__dt": strconv.FormatInt(1200+time.Now().UnixNano()%4000, 10),
			"__t":  strconv.FormatInt(time.Now().UnixMilli(), 10),
		}
		var out struct {
			Data struct {
				Status int `json:"status"`
				SaveAs struct {
					TopFIDs []string `json:"save_as_top_fids"`
					TopFID  string   `json:"save_as_top_fid"`
				} `json:"save_as"`
				SaveAsTopFIDs []string `json:"save_as_top_fids"`
				SaveAsTopFID  string   `json:"save_as_top_fid"`
			} `json:"data"`
		}
		if err := d.request(ctx, "/task", http.MethodGet, q, nil, &out); err != nil {
			return nil, fmt.Errorf("查询夸克转存任务: %w", err)
		}
		if out.Data.Status == 2 {
			ids := out.Data.SaveAs.TopFIDs
			if len(ids) == 0 {
				ids = out.Data.SaveAsTopFIDs
			}
			if len(ids) == 0 && out.Data.SaveAs.TopFID != "" {
				ids = []string{out.Data.SaveAs.TopFID}
			}
			if len(ids) == 0 && out.Data.SaveAsTopFID != "" {
				ids = []string{out.Data.SaveAsTopFID}
			}
			return ids, nil
		}
		if out.Data.Status == 3 {
			return nil, errors.New("夸克转存任务失败")
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(350 * time.Millisecond):
		}
	}
	return nil, errors.New("夸克转存任务超时")
}

// TransferShare saves a Quark share into <targetRoot>/<folderName> under the
// drive root and waits for the save task to complete.
func (d *Driver) TransferShare(ctx context.Context, shareURL, passcode, targetRoot, folderName string) (*ShareTransferResult, error) {
	pwdID, pwdCode, err := parseQuarkShareURL(shareURL, passcode)
	if err != nil {
		return nil, err
	}
	stoken, shareTitle, err := d.shareToken(ctx, pwdID, pwdCode)
	if err != nil {
		return nil, err
	}
	items, err := d.shareRootItems(ctx, pwdID, stoken)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, errors.New("分享目录为空")
	}
	root := strings.Trim(strings.TrimSpace(targetRoot), "/")
	if root == "" {
		root = "影库资源"
	}
	name := sanitizeShareFolderName(folderName)
	if strings.TrimSpace(folderName) == "" {
		name = sanitizeShareFolderName(shareTitle)
	}
	folderPath := root + "/" + name
	folderID, err := d.EnsureDir(ctx, folderPath)
	if err != nil {
		return nil, fmt.Errorf("创建转存目录: %w", err)
	}
	var allSaved []string
	var lastTask string
	for start := 0; start < len(items); start += 50 {
		end := start + 50
		if end > len(items) {
			end = len(items)
		}
		taskID, saved, err := d.saveShareBatch(ctx, pwdID, stoken, folderID, items[start:end])
		if err != nil {
			return nil, err
		}
		lastTask = taskID
		allSaved = append(allSaved, saved...)
	}
	return &ShareTransferResult{
		ShareTitle: shareTitle,
		FolderID:   folderID,
		FolderPath: folderPath,
		SavedFIDs:  allSaved,
		TaskID:     lastTask,
	}, nil
}
