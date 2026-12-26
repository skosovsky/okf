---
type: Metric
title: How many jobs did we process?
semantic_model: /models/delivery.ossie.yaml
semantic_model_version: sha256:687723fc9bafdfa2d7b660d744d13b4a49b5c139d21cd28c13681e5815c57dcc
---
# How many jobs did we process?

Use the [distinct jobs metric](models/delivery.ossie.yaml#metric:distinct_jobs).
A retry is another attempt at the same job. Count each job only once.
If the model changes, review the definition before using it again.
