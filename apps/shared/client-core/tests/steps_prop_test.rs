//! The steps list's rule, over generated histories: however pages and live `step` events interleave, replays and
//! repeats included, the list holds every step it was given once, in index order, and paging from `after` until
//! `more` is false reaches every step the thread has.

mod support;

use client_core::view::STEPS_PAGE;
use client_core::wire::{self as pb, stream_event::Body};
use support::{core_of, ev};

/// A small seeded generator, so every case can be run again from its seed.
struct Rng(u64);

impl Rng {
    const fn next(&mut self) -> u64 {
        self.0 ^= self.0 << 13;
        self.0 ^= self.0 >> 7;
        self.0 ^= self.0 << 17;
        self.0
    }
    fn below(&mut self, n: u64) -> u64 {
        self.next() % n.max(1)
    }
}

fn step(index: i32) -> pb::Step {
    pb::Step {
        index,
        at_ms: i64::from(index),
        kind: if index % 3 == 0 { "computer" } else { "tool" }.to_owned(),
        label: format!("step {index}"),
        status: "done".to_owned(),
        ..Default::default()
    }
}

fn live(seq: u64, index: i32) -> pb::StreamEvent {
    ev(
        "thread:t1",
        seq,
        &format!("step:{index}"),
        0,
        Body::Step(step(index)),
    )
}

/// What `thread.steps` answers on a thread of `total` steps.
fn answer(total: i32, after: i32) -> pb::Steps {
    pb::Steps {
        steps: (after + 1..=total.min(after + STEPS_PAGE))
            .map(step)
            .collect(),
    }
}

#[test]
fn pages_and_live_steps_fold_to_each_step_once_in_order() {
    for seed in 1..=200_u64 {
        let mut rng = Rng(seed.wrapping_mul(0x9E37_79B9_7F4A_7C15) | 1);
        let total = i32::try_from(rng.below(300)).unwrap_or_default() + 1;
        let mut core = core_of([]);
        let mut given = std::collections::BTreeSet::new();
        // The stream replays a suffix of the steps live, some of them twice.
        let from = i32::try_from(rng.below(u64::try_from(total).unwrap_or(1))).unwrap_or(0) + 1;
        let mut live_steps: Vec<i32> = (from..=total).collect();
        for _ in 0..rng.below(20) {
            let i = usize::try_from(rng.below(live_steps.len() as u64)).unwrap_or(0);
            if let Some(&x) = live_steps.get(i) {
                live_steps.push(x);
            }
        }
        let mut seq = 0_u64;
        let mut li = 0;
        loop {
            let v = core.steps("t1");
            let idx: Vec<i32> = v.rows.iter().map(|r| r.index).collect();
            assert!(
                idx.windows(2).all(|w| w[0] < w[1]),
                "seed {seed}: not in order once: {idx:?}"
            );
            let want: Vec<i32> = given.iter().copied().collect();
            assert_eq!(idx, want, "seed {seed}");
            let page_next = v.more && rng.below(2) == 0;
            if page_next {
                let p = answer(total, v.after);
                given.extend(p.steps.iter().map(|s| s.index));
                core.add_steps("t1", &p);
            } else if let Some(&i) = live_steps.get(li) {
                li += 1;
                // A repeat arrives again with its first seq, as a replay sends it.
                let s = if given.contains(&i) {
                    u64::try_from(i).unwrap_or(0)
                } else {
                    seq + 1
                };
                seq = seq.max(s);
                core.ingest(live(s, i));
                given.insert(i);
            } else if v.more {
                let p = answer(total, v.after);
                given.extend(p.steps.iter().map(|s| s.index));
                core.add_steps("t1", &p);
            } else {
                break;
            }
        }
        let v = core.steps("t1");
        let idx: Vec<i32> = v.rows.iter().map(|r| r.index).collect();
        assert_eq!(
            idx,
            (1..=total).collect::<Vec<_>>(),
            "seed {seed}: paging reached every step"
        );
    }
}
