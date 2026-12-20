// Same limits as the API (see internal/market/tags.go).
export const MAX_TAGS = 5
const MAX_TAG_LENGTH = 24

/** Caps the length by characters, so emojis are never cut in half. */
export const clipTag = (text: string) => Array.from(text).slice(0, MAX_TAG_LENGTH).join('')

/** Unifies a tag like the API does: "#LAN  Party" and "lan party" are the same. */
function normalizeTag(raw: string) {
  const name = raw.trim().replace(/^#+/, '').trim().replace(/\s+/g, ' ').toLowerCase()
  return clipTag(name).trim()
}

/** Adds comma separated tags. Duplicates and tags over the limit are dropped. */
export function addTags(tags: string[], text: string) {
  const added = text.split(',').map(normalizeTag).filter(Boolean)
  return [...new Set([...tags, ...added])].slice(0, MAX_TAGS)
}
