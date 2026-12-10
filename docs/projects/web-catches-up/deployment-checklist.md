# The web catches up: deployment checklist

One production action per item, in order. Authoritative for deploy state. An item starts only when the item before
it is verified, and only after a person confirms it. No migration and no wire change: each web release is the stack's
web image, released with the broker.

- [ ] R.1 Web image with P1. After: T.1 to T.3. Confirmed by: Verify: New Thread from a thread and from the
      Overview's plus starts a thread on the live broker, at Mac and phone widths. Rollback: the previous web image.
      Result:
- [ ] R.2 Web image with P2. After: T.4 to T.9, R.1. Confirmed by: Verify: a machine's Screen grid shows its
      desktops; Control drives the standing sandbox and hands back. Rollback: the previous web image. Result:
- [ ] R.3 Web image with P3. After: T.10 to T.15, R.2. Confirmed by: Verify: a file opens in the viewer; an upload
      lands in `uploads/` and goes with a message. Rollback: the previous web image. Result:
- [ ] R.4 Web image with P4. After: T.16 to T.19, R.3. Confirmed by: Verify: on a phone, four tabs, search on
      Projects, the Library under the Overview's Files. Rollback: the previous web image. Result:
- [ ] R.5 Web image with P5. After: T.20 to T.24, T.27, R.4. Confirmed by: Verify: picture in picture, Text size,
      the palette's files, the Mascot, no Always Allow. Rollback: the previous web image. Result:
- [ ] R.6 Desktop release through `release.yml` and `desktop.yml` (Windows and Linux installers). After: S1, T.25,
      T.26. Confirmed by: Verify: a fresh install shows Server, signs in to the broker and opens a project; a restart
      opens the broker again. Rollback: the previous installer from the GitHub release. Result:
- [ ] R.7 Watch R.1 to R.6 for 7 days: web errors in the broker's log for the web routes, the e2e:web lane on `main`,
      reports from desktop users. Stop if: a screen fails to load or a desktop cannot reach its broker. Result:
