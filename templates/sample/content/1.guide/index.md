---
title: Guide
description: Install Sample Queue and run a first job.
navigation:
  icon: i-lucide-book-open
---

Install the package and submit a job:

```python
from sample_queue import Job, submit

submit(Job("resize", payload={"width": 640}))
```

The [elements](/guide/elements) page shows every element a page can hold,
and [configuration](/guide/configuration) lists the settings.
