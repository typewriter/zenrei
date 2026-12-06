import { useEffect, useState } from 'react'

export interface Fetched<T> {
  /** The query the data (or error) belongs to. */
  query: string
  data?: T
  error?: unknown
}

/**
 * Fetches fetcher(query) whenever query changes. Until the new response
 * arrives the previous one is kept, so the caller can show it with a spinner
 * (compare the returned query with the current one). Responses to outdated
 * queries are discarded.
 */
export function useFetched<T>(
  query: string,
  fetcher: (q: string, signal: AbortSignal) => Promise<T>,
): Fetched<T> | undefined {
  const [state, setState] = useState<Fetched<T>>()
  useEffect(() => {
    const ctrl = new AbortController()
    fetcher(query, ctrl.signal).then(
      (data) => setState({ query, data }),
      (error) => {
        if (!ctrl.signal.aborted) {
          console.error(error)
          setState({ query, error })
        }
      },
    )
    return () => ctrl.abort()
  }, [query, fetcher])
  return state
}

/** Returns value once it has stopped changing for delay milliseconds. */
export function useDebounced<T>(value: T, delay: number): T {
  const [debounced, setDebounced] = useState(value)
  useEffect(() => {
    const t = setTimeout(() => setDebounced(value), delay)
    return () => clearTimeout(t)
  }, [value, delay])
  return debounced
}
