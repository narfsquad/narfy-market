/** Splits the text of a TagsField. The API unifies case and drops duplicates. */
export function parseTags(text: string) {
  return text
    .split(',')
    .map((tag) => tag.trim())
    .filter(Boolean)
}
