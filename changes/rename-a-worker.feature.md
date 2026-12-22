### Web and desktop

- A worker's page has a Name field: rename a worker after it joined. Agents' "Runs on" lists and connections that
  name the worker follow the new name.

### Broker

- `machine.decide` with `update` takes `name`. A daemon that is connected takes the new name at once, so its next
  runs carry it.
