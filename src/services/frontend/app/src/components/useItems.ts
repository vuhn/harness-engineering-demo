import { useCallback, useState } from 'react'
import { listItems, type Item, type ItemPage } from '../api/folders'
import { useLoad } from './useLoad'

interface More {
  /** The first page these follow: a list that was read again starts over. */
  first: ItemPage
  items: Item[]
  next: string
}

/** The items of a folder, or of the top level when folderId is '', page by page. */
export function useItems(tenantId: string, folderId: string) {
  const { data: first, ...state } = useLoad(useCallback(() => listItems(tenantId, folderId), [tenantId, folderId]))
  const [kept, setKept] = useState<More>()
  const [failure, setFailure] = useState<{ first: ItemPage; error: unknown }>()
  const [reading, setReading] = useState<ItemPage>()

  const more = first && kept?.first === first ? kept : { items: [], next: first?.next_page_token ?? '' }
  const showMore = async () => {
    if (!first) return
    setReading(first)
    setFailure(undefined)
    try {
      const page = await listItems(tenantId, folderId, more.next)
      setKept({ first, items: [...more.items, ...page.items], next: page.next_page_token })
    } catch (error) {
      setFailure({ first, error })
    }
    setReading(undefined)
  }

  return {
    ...state,
    items: first && [...first.items, ...more.items],
    hasMore: more.next !== '',
    showMore,
    readingMore: first !== undefined && reading === first,
    moreError: first && failure?.first === first ? failure.error : undefined,
  }
}
