# Guided onboarding: deployment checklist

One production action per item, in order. Authoritative for deploy state. An item starts only when the item before
it is verified, and only after a person confirms it.

- [x] R.1 The owner claims the broker at zeus.thinkmay.net with its setup link: on 2026-12-10 it had no owner, and
      every visitor got the claim screen (finding L1). After: none. Confirmed by: the owner. Verify: `/v1/auth/state` answers
      `"setup":false`. Rollback: none needed. Result: 2026-12-14 17:10Z, `/v1/auth/state` answers `"setup":false`;
      one user in `users`.
- [ ] R.2 The owner's server pulls the P1 scripts (`git pull`, `mise run doctor`). After: T.1 to T.6. Confirmed by:
      Verify: doctor prints the first-run list and the downloads line. Rollback: the previous scripts. Result:
      2026-12-14: the server's checkout is at `22e9db79`; doctor not run for this item.
- [ ] R.3 Broker and web app with P2. After: T.7 to T.11. Confirmed by: Verify: a fresh local stack claimed with a
      passkey; the owner's sign-in unchanged. Rollback: previous images. Result:
- [ ] R.4 Broker and web app with P3 (v1.62). After: T.12 to T.19. Confirmed by: Verify: pair a computer to the owner's
      broker and watch each stage; existing computers reconnect. Rollback: previous images (fields are additive).
      Result: 2026-12-14: the broker and web app with P2 to P5 run on the server (`22e9db79`, built from source at
      16:51Z); both computers reconnected. R.3's fresh stack and R.4's watched pairing are not done.
- [ ] R.5 Watch R.4 for 24 hours: computers online stay at the count before; no pairing failure the card did not show.
      Stop if: a paired computer cannot reconnect. Result:
- [ ] R.6 Apple apps with P2 to P4 to TestFlight (Xcode Cloud, after the merge). After: T.10, T.19, T.22. Confirmed
      by: Verify: onboarding and Add a Machine on an iPhone and the Mac. Rollback: the previous build. Result:
- [ ] R.7 Web app with P4. After: T.20 to T.24. Confirmed by: Verify: Getting started on a new workspace. Rollback:
      previous web image. Result:
- [ ] R.8 Broker with P5; the owner runs `configure --github-app` on the server if it has no App. After: T.25 to
      T.27. Confirmed by: Verify: repositories list in New Project without a restart. Rollback: previous broker; the
      App stays in OpenBao. Result: 2026-12-14: the server runs P5 and holds `github-app.pem`; the New Project
      check is not done.
