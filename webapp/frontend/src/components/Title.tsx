export default function Title() {
  return (
    <div className="container-fluid">
      <div className="row bg-light">
        <div className="col-12">
          <h1>
            Zenrei <span className="small text-muted">beta</span>
          </h1>
          {/* from Japanese: 前例, "precedent" */}
          <p className="small">
            <span className="badge text-bg-secondary">Ruby only</span>{' '}
            クラス名，メソッド名，変数名の使用実績をGitHubスター数上位リポジトリから検索 (
            <a href="https://github.com/typewriter/zenrei#api">API版</a>)
          </p>
        </div>
      </div>
    </div>
  )
}
