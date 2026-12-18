// Finds component syntax that GitHub-flavored Markdown does not have:
// an MDC block (a line starting with "::" and a component name),
// or a Docyard or Nuxt UI element written as HTML.
// Fenced code is skipped, since code may hold "::" (Rust paths such as a::b::C).
export function componentSyntax(markdown: string): string[] {
  const found: string[] = [];
  let fence: string | null = null;
  for (const line of markdown.split("\n")) {
    const marker = /^ {0,3}(`{3,}|~{3,})/.exec(line)?.[1];
    if (fence) {
      if (marker && marker[0] === fence[0] && marker.length >= fence.length) {
        fence = null;
      }
      continue;
    }
    if (marker) {
      fence = marker;
      continue;
    }
    if (/^\s*:{2,}[A-Za-z]/.test(line)) found.push(line);
    if (/<(docyard-|u-)/.test(line)) found.push(line);
  }
  return found;
}
