export function useCitations() {
  const route = useRoute();
  const cited = useState<string[]>(`docyard:cite:${route.path}`, () => []);

  function register(keys: string[]) {
    for (const key of keys) {
      if (!cited.value.includes(key)) cited.value.push(key);
    }
  }

  return { cited, register };
}
