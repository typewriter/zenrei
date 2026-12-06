import type { Name } from '../api'

const typeNames: Record<number, string> = {
  10: 'クラス',
  11: 'モジュール',
  20: 'メソッド',
  30: '変数',
  31: '引数',
  32: 'インスタンス変数',
  33: 'グローバル変数',
  34: 'クラス変数',
}

export default function Result({ result }: { result: Name }) {
  return (
    <div className="card bg-light">
      <div className="card-body p-1 small ellipsis">
        <strong>{result.Name}</strong> ({typeNames[result.Type]})
        <br />
        <a href={`https://github.com/${result.Repository}`}>{result.Repository}</a>: {result.Filename}
      </div>
    </div>
  )
}
