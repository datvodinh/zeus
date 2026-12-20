### Broker

- Computers mount the projects' assets from the stack's SeaweedFS. The broker gave them SeaweedFS's address on the
  stack's own network, which no computer reaches, so the mount never worked. The broker now relays each computer's
  signed requests for the bucket from its own address, over its HTTPS. A stack that runs SeaweedFS gets this from
  `mise run configure`, which sets `S3_PUBLIC_ENDPOINT` to the broker's address; run it once after upgrading.
