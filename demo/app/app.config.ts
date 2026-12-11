export default defineAppConfig({
  // Navigation lives only in the left sidebar; the header keeps the logo,
  // search, and toggles but drops its menu of top-level sections.
  header: {
    navigation: "sidebar",
    // The Theme page is a Vue page, outside the content tree.
    extraLinks: [
      { label: "Theme", to: "/theme", icon: "i-lucide-sliders-horizontal" },
    ],
    // Sidebar sections, top to bottom: Home, then labeled groups of
    // top-level pages. Pages not listed here would follow in a trailing
    // unlabeled section.
    sidebarSections: [
      { paths: ["/"] },
      {
        label: "Showcases",
        paths: [
          "/components",
          "/quarto",
          "/mdc",
          "/markdoc",
          "/notebook",
          "/heroes",
          "/references",
          "/theme",
        ],
      },
      {
        label: "API reference",
        paths: [
          "/api/docyard_demo_py",
          "/api/docyard_demo_rs",
          "/api/docyard-demo-ts",
          "/api/widgets",
        ],
      },
      { label: "Writing", paths: ["/blog", "/papers"] },
      { label: "About", paths: ["/about", "/roadmap", "/contact", "/legal"] },
    ],
  },
  docyard: {
    name: "Docyard Demo",
    repoUrl: "https://github.com/docyard-project/docyard",
    description: "Demo and fixture site for the Docyard framework.",
    authors: {
      jane: { name: "Jane Doe" },
    },
    pages: {
      "/roadmap": "about",
    },
    blog: {
      // Small on purpose: the demo's 2 posts exercise pagination.
      postsPerPage: 1,
      feed: {
        title: "Docyard Demo Blog",
        description: "Fixture posts for the blog page type.",
      },
    },
  },
});
