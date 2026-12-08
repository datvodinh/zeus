# Changelog

## 1.0.0 (2026-12-08)


### Features

* **broker:** machines reach the broker through its public address ([#200](https://github.com/datvodinh/zeus/issues/200)) ([e83a2c5](https://github.com/datvodinh/zeus/commit/e83a2c501bd4b1899acfbf6a32df66963f020ec4))
* **broker:** OpenAPI specs for the plain HTTP, checked in every e2e test ([4968d04](https://github.com/datvodinh/zeus/commit/4968d0474cf17d067ac42238eb6c3303655d9434))
* **broker:** the machine CA's key in OpenBao ([fb5b402](https://github.com/datvodinh/zeus/commit/fb5b402da1ae65e16ded52e9a6d4a981e3638a6c))
* connections hand agents stand-ins; the run's egress proxy puts the values in ([83e84bb](https://github.com/datvodinh/zeus/commit/83e84bb8ac201304653942d538be76b07147d300))
* **deploy:** compose stacks for dev and production, with OpenBao and S3 ([2399334](https://github.com/datvodinh/zeus/commit/239933495d7d5de3e2730dd99a14f0cc75e59141))
* **git:** pull requests, checks, merge and a thread's own changes on the wire ([06fd617](https://github.com/datvodinh/zeus/commit/06fd61736a3efaf42f0b1268d2feac1c404a5ba7))
* memory as files (ADR 0009 phase 4) ([7de90f4](https://github.com/datvodinh/zeus/commit/7de90f49fa68f6c18f2d345536f486b6b5e9f49f))
* one repository a project (ADR 0009 phase 1) ([824a3a6](https://github.com/datvodinh/zeus/commit/824a3a6a46c0b64188c64dcbd569063038150888))
* sign-ins stay on each worker, which says what is signed in, and Connections ([2011f41](https://github.com/datvodinh/zeus/commit/2011f41d7ef7f9c0008ea065e8aa1b6213a52a89))
* the integration branch (ADR 0009 phase 2) ([38f757d](https://github.com/datvodinh/zeus/commit/38f757db7d8d91055b57b434119e554ff90fb115))
* the state writer (ADR 0009 phase 3) ([70b5e01](https://github.com/datvodinh/zeus/commit/70b5e01b6c8773ed162dbf233f2326b7cf666ed3))
* **web:** four sidebar sections, what a worker says of itself, VS Code on a worker ([8d6cbcc](https://github.com/datvodinh/zeus/commit/8d6cbcc1021870fd58013b53d77a0bd35f254589))


### Bug Fixes

* **broker:** a thread record read earlier never goes out after a newer one ([dd86511](https://github.com/datvodinh/zeus/commit/dd865111da045610dd4683411d6027ed75042973))
* **broker:** only the app's rule decides who may frame the editor ([02b30ae](https://github.com/datvodinh/zeus/commit/02b30aee64a7f006e5f02c611987fa08a567a138))
* **broker:** the Schedules tab lists schedules of projects on their computers ([#202](https://github.com/datvodinh/zeus/issues/202)) ([d0b347f](https://github.com/datvodinh/zeus/commit/d0b347fc32fe7469652ddbc9306b9dfaae0a80ee))
* **events:** store each run event once, and never leave an app behind a burst ([b930a43](https://github.com/datvodinh/zeus/commit/b930a4372b483ae464c5c8d8e92ce04d860be4f5))
* **events:** store each run event once, and never leave an app behind a burst ([a72ab01](https://github.com/datvodinh/zeus/commit/a72ab01d4a22c623575f3342780b1f729bbdf6ba))
* **threads:** one active run per thread, and runs lost in a daemon restart start again ([013673c](https://github.com/datvodinh/zeus/commit/013673c96be4912f4b7a57f36807919784f7fdc8))
* **threads:** one active run per thread, and runs lost in a daemon restart start again ([8cd7e23](https://github.com/datvodinh/zeus/commit/8cd7e234b41af71ab910cfd254091407395c1147))
