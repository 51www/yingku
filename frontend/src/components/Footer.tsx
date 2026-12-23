export function Footer() {
  return (
    <footer className="footer">
      <div className="container footer__inner">
        <span className="footer__copy">© {new Date().getFullYear()} 影库</span>
      </div>
    </footer>
  );
}