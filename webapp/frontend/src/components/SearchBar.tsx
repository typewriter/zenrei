import { useState } from 'react'
import * as api from '../api'
import { useDebounced, useFetched, type Fetched } from '../useFetched'
import Result from './Result'
import Spinner from './Spinner'
import Suggest from './Suggest'
import SynonymKey from './SynonymKey'

function Failed<T>({ fetched }: { fetched?: Fetched<T> }) {
  if (!fetched?.error) return null
  return <p className="text-danger">読み込みに失敗しました．</p>
}

export default function SearchBar() {
  const [keyword, setKeyword] = useState('')
  const query = useDebounced(keyword.trim(), 250)
  const suggests = useFetched(query, api.suggest)
  const synonyms = useFetched(query, api.synonyms)
  const results = useFetched(query, api.search)
  const loading = (f?: Fetched<unknown>) => keyword.trim() !== query || f?.query !== query

  return (
    <div className="container-fluid">
      <div className="row mt-1">
        <div className="col-12">
          <form className="d-flex flex-wrap align-items-center gap-1" onSubmit={(e) => e.preventDefault()}>
            <label htmlFor="keyword">調べたいクラス/メソッド/変数名:</label>
            <input
              id="keyword"
              className="form-control w-auto mw-100"
              size={40}
              placeholder="certificate"
              autoFocus
              autoComplete="off"
              spellCheck={false}
              value={keyword}
              onChange={(e) => setKeyword(e.target.value)}
            />
          </form>
        </div>
      </div>
      <div className="row mt-1">
        <div className="col-5 col-md-4 col-xl-2 mt-1">
          <p>
            <strong>使用頻度</strong>
            <Spinner show={loading(suggests)} />
            <br />
            <span className="small text-muted">頻度順，前方一致</span>
          </p>
          <Failed fetched={suggests} />
          {suggests?.data?.map((s) => (
            <Suggest key={s.Name} suggest={s} keyword={suggests.query} onUse={setKeyword} />
          ))}
          {suggests?.data?.length === 0 && <p>見つかりませんでした．</p>}
        </div>
        <div className="col-7 col-md-8 col-xl-6 mt-1">
          <p>
            <strong>各単語ごとの類語</strong>
            <Spinner show={loading(synonyms)} />
            <br />
            <span className="small text-muted">日本語WordNetによる</span>
          </p>
          <Failed fetched={synonyms} />
          <div className="container-fluid">
            <div className="row">
              {[...(synonyms?.data ?? [])].map(([word, groups]) => (
                <SynonymKey key={word} word={word} groups={groups} />
              ))}
            </div>
          </div>
        </div>
        <div className="col-12 col-xl-4 mt-1">
          <p>
            <strong>
              使用箇所{' '}
              {results?.data && results.data.length > 100 && <span>(100〜 件)</span>}
              {results?.data && results.data.length > 0 && results.data.length <= 100 && (
                <span>({results.data.length} 件)</span>
              )}
            </strong>
            <Spinner show={loading(results)} />
            <br />
            <span className="small text-muted">辞書順，前方一致，大文字小文字を区別</span>
          </p>
          <Failed fetched={results} />
          {results?.data?.map((r, i) => (
            <Result key={i} result={r} />
          ))}
          {results?.data?.length === 0 && <p>{results.query} にマッチする結果が見つかりませんでした．</p>}
        </div>
      </div>
    </div>
  )
}
