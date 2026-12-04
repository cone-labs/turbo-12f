export function plainTitle(raw: string): string {
  return raw
    .replace(/\[([^\]]*)\]\([^)]*\)/g, "$1")
    .replace(/^(?:[\s#>]+|[-*+]\s+)*/, "")
    .replace(/\*\*|__|~~|`/g, "")
    .replace(/(?<![\p{L}\p{N}_])_([^_\n]+)_(?![\p{L}\p{N}_])|\*([^*\n]+)\*/gu, "$1$2")
    .replace(/\s+/g, " ")
    .trim()
}
