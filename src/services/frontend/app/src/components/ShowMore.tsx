import { Button } from 'antd'
import { LoadError } from './LoadError'
import type { useItems } from './useItems'

/** Reads the next page of a list, when there is one. */
export function ShowMore({ list }: { list: ReturnType<typeof useItems> }) {
  if (list.moreError !== undefined) {
    return <LoadError error={list.moreError} failed="The next items could not be loaded." onRetry={list.showMore} />
  }
  if (!list.hasMore) return null
  return (
    <Button className="show-more" onClick={list.showMore} loading={list.readingMore}>
      Show more
    </Button>
  )
}
