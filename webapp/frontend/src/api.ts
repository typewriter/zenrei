// Client for the public API (/v1). The response shapes are documented in README.md.

export interface Name {
  Repository: string
  Filename: string
  Type: number
  Name: string
}

export interface Count {
  Name: string
  Type: number
  Count: number
}

interface Synonym {
  Synset: string
  Lang: string
  Name: string
}

/** Synonyms of one word: synset -> language ("eng", "jpn") -> lemmas. */
export type SynonymGroups = Map<string, Record<string, string[]>>

async function get<T>(path: string, q: string, signal: AbortSignal): Promise<T> {
  const res = await fetch(`/v1/${path}?q=${encodeURIComponent(q)}`, { signal })
  if (!res.ok) {
    throw new Error(`${path}: HTTP ${res.status}`)
  }
  return res.json()
}

/** Uses of names starting with q (case sensitive). Over 100 means "100 or more". */
export async function search(q: string, signal: AbortSignal): Promise<Name[]> {
  const data = await get<Record<string, Name[] | null>>('search', q, signal)
  return data[q] ?? []
}

/** The 50 most used names starting with q (case insensitive). */
export async function suggest(q: string, signal: AbortSignal): Promise<Count[]> {
  return (await get<Count[] | null>('suggest', q, signal)) ?? []
}

/** Synonyms of each `_`-separated word of q, in order of the words. */
export async function synonyms(q: string, signal: AbortSignal): Promise<Map<string, SynonymGroups>> {
  const words = [...new Set(q.toLowerCase().split('_').filter((w) => w !== ''))]
  const lists = await Promise.all(words.map((w) => get<Synonym[] | null>('synonym', w, signal)))
  const result = new Map<string, SynonymGroups>()
  words.forEach((word, i) => {
    const groups: SynonymGroups = new Map()
    for (const s of lists[i] ?? []) {
      let byLang = groups.get(s.Synset)
      if (!byLang) {
        byLang = {}
        groups.set(s.Synset, byLang)
      }
      ;(byLang[s.Lang] ??= []).push(s.Name)
    }
    result.set(word, groups)
  })
  return result
}
