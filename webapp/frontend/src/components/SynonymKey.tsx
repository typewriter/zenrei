import type { SynonymGroups } from '../api'

interface Props {
  word: string
  groups: SynonymGroups
}

export default function SynonymKey({ word, groups }: Props) {
  return (
    <div className="col-12 col-md-6">
      <div className="card">
        <div className="card-body p-2">
          <p className="card-text">
            <strong>{word}</strong>
            {groups.size === 0 && <span> 見つかりませんでした．</span>}
          </p>
          {[...groups].map(([synset, byLang]) => (
            <div className="card small" key={synset}>
              <div className="card-body p-1 ellipsis">
                {byLang.eng?.join(', ')}
                <br />
                <span className="text-muted">{byLang.jpn?.join('，')}</span>
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}
