package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/nianzhibai/91/backend/internal/drives/quark"
)

// transferQuarkShare saves a PanSou Quark share into the target drive folder and
// schedules a scan so the transferred files appear in the library.
func (a *App) transferQuarkShare(ctx context.Context, driveID, shareURL, passcode, targetRoot, title string) (*quark.ShareTransferResult, bool, error) {
	if a == nil || a.registry == nil {
		return nil, false, errors.New("drive registry is unavailable")
	}
	drv, ok := a.registry.Get(driveID)
	if !ok {
		return nil, false, errors.New("夸克存储未挂载")
	}
	qd, ok := drv.(*quark.Driver)
	if !ok {
		return nil, false, fmt.Errorf("存储 %s 不是夸克网盘", driveID)
	}
	result, err := qd.TransferShare(ctx, shareURL, passcode, targetRoot, title)
	if err != nil {
		return nil, false, err
	}
	scheduled := a.scheduleScan(context.Background(), driveID)
	return result, scheduled, nil
}
