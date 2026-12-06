import type { Count } from '../api'

interface Props {
  suggest: Count
  keyword: string
  onUse: (name: string) => void
}

export default function Suggest({ suggest, keyword, onUse }: Props) {
  return (
    <div className="wrap-anywhere">
      {suggest.Name === keyword ? (
        <strong>{suggest.Name}</strong>
      ) : (
        <a
          href="#"
          onClick={(e) => {
            e.preventDefault()
            onUse(suggest.Name)
          }}
        >
          {suggest.Name}
        </a>
      )}{' '}
      <span className="small text-muted">{suggest.Count}箇所</span>
    </div>
  )
}
