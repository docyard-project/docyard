// A stored minimark body as standard hast.
// Nuxt Content stores a node as a string or [tag, props, ...children].
// Props keep their source names ("last-run", "v-slot:match");
// a non-string prop is stored as ":name" holding JSON.
import type { Element, ElementContent, Properties, Root } from "hast";
import type { MinimarkChild } from "../../app/utils/leadParagraph";

// Props become properties. A ":name" prop is parsed as JSON and stored as
// "name"; a malformed one keeps its text. Every class list, from a "class" or
// a "className" prop, string or array, becomes an array in "className".
function toProperties(props: Record<string, unknown>): Properties {
  const properties: Properties = {};
  for (const [key, value] of Object.entries(props)) {
    if (key.startsWith(":")) {
      const name = key.slice(1);
      try {
        properties[name] = JSON.parse(String(value)) as Properties[string];
      } catch {
        properties[name] = String(value);
      }
    } else if (key === "class" || key === "className") {
      const list = Array.isArray(value)
        ? value.map(String)
        : String(value).split(/\s+/);
      properties.className = list.filter(Boolean);
    } else {
      properties[key] = value as Properties[string];
    }
  }
  return properties;
}

function toNode(node: MinimarkChild): ElementContent {
  if (typeof node === "string") return { type: "text", value: node };
  const [tagName, props, ...children] = node;
  const element: Element = {
    type: "element",
    tagName,
    properties: toProperties(props ?? {}),
    children: children.map(toNode),
  };
  return element;
}

export function minimarkToHast(value: readonly MinimarkChild[]): Root {
  return { type: "root", children: value.map(toNode) };
}
