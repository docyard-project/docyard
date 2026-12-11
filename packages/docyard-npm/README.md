# docyard

The [Docyard](https://docyard-project.github.io) command line:
documentation sites and API references for software projects.

```sh
bun add --global docyard
docyard init
docyard dev
```

Building a site needs Node 24 or newer, with npm or Bun.
The theme is part of the command;
[`@docyard/theme`](https://www.npmjs.com/package/@docyard/theme)
is for projects that maintain their own Nuxt application.

The package also re-exports
[`@docyard/core`](https://www.npmjs.com/package/@docyard/core),
the extractor's JavaScript bindings.
