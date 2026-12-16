### Everywhere

- An agent's computer no longer writes a project's assets in the bucket. A run reads them through a mount that is now read only and leaves a new or changed asset in its staging folder (`$PROJECT_STAGING`): when its turn ends the file goes to its computer's own staging folder in the bucket and is proposed, and once the coordinator accepts it the broker copies it into the project's folder. A run removes an asset with `file_propose` and `delete`.
- The coordinator accepts only the version of a thread's file it was shown: a newer version from the thread is a proposal with an id of its own, and accepting the old id answers that it was replaced.

### Broker

- A computer's keys to the bucket read the workspace's assets and write only its own staging folder, `<workspace>/staging/<machine>/`. The broker sets every computer's keys to that when it starts, so keys made before take it too.
- The broker writes a project's assets only for the computer that holds the project, and checks a staged file against the hash its proposal named before it copies it in.
- The daemon listener takes a run's staged file at `POST /v1/files/{run}/staged`.
- With one key for every computer (`BROKER_S3_WORKER_ACCESS_KEY`, for a server with no IAM API) the broker cannot scope the key: only the read-only mount keeps a computer from writing the assets.

### Daemon

- The bucket mount is read only, and a run in a worktree gets a staging folder, sent when its turn ends.
- A computer with keys of its own mounts a workspace's assets before the first one is there: the mount used to fail until then.

### Upgrading

- Offer this version's daemon as soon as the broker runs it (sign it into the broker's downloads folder, as `docs/product/infrastructure/updates.md` says under Self-update). A computer whose daemon is older can no longer write the assets: its runs' writes through the mount fail, and a project it holds takes no binary until it updates.
