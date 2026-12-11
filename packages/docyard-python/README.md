# docyard

The [Docyard](https://docyard-project.github.io) command line
and Python bindings for its API extractor.

```sh
pip install docyard
docyard init
docyard dev
```

Building a site needs Node 24 or newer, with npm or [Bun](https://bun.sh).

```python
import docyard

files = docyard.extract("docyard.toml")  # one dict per [[api]], and per version of a versioned one
```
