import withNuxt from "./.nuxt/eslint.config.mjs";

export default withNuxt({
  rules: {
    "vue/multi-word-component-names": "off",
    // Prettier writes void elements as <img />.
    "vue/html-self-closing": ["warn", { html: { void: "always" } }],
    // An optional prop without a default is undefined, which the components
    // check for.
    "vue/require-default-prop": "off",
  },
});
