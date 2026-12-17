use serde_json::{Map, Value};

use super::{list, text_of};
use crate::view::{ChartSeriesVm, ChartTickVm, ChartVm};

/// The app's chart grays, 1 to 6, one a series (a pie's slices take them in turn).
const SHADES: u32 = 6;

/// A chart from chart.json, or from a slide's chart.
pub(super) fn chart(m: &Map<String, Value>) -> ChartVm {
    let kind = match text_of(m, "type").as_str() {
        k @ ("bar" | "line" | "area" | "pie") => k.to_owned(),
        _ => "bar".to_owned(),
    };
    let labels: Vec<String> = list(m, "labels")
        .iter()
        .map(|v| v.as_str().unwrap_or_default().to_owned())
        .collect();
    let stacked = m.get("stacked").and_then(Value::as_bool).unwrap_or(false)
        && (kind == "bar" || kind == "area");
    let (prefix, suffix) = (text_of(m, "prefix"), text_of(m, "suffix"));
    let raw: Vec<(String, Vec<Option<f64>>)> = list(m, "series")
        .iter()
        .filter_map(Value::as_object)
        .map(|s| {
            let values = (0..labels.len())
                .map(|i| list(s, "values").get(i).and_then(Value::as_f64))
                .collect();
            (text_of(s, "name"), values)
        })
        .collect();
    let decimals = raw
        .iter()
        .flat_map(|(_, v)| v.iter().flatten())
        .map(|x| decimals_of(*x))
        .max()
        .unwrap_or(0);
    let series = raw
        .into_iter()
        .enumerate()
        .map(|(i, (name, values))| ChartSeriesVm {
            shown: values
                .iter()
                .map(|v| v.map_or_else(String::new, |x| written(x, decimals, &prefix, &suffix)))
                .collect(),
            name,
            values,
            shade: shade(i),
        })
        .collect::<Vec<_>>();
    let mut out = ChartVm {
        kind,
        title: text_of(m, "title"),
        caption: text_of(m, "caption"),
        labels,
        series,
        stacked,
        ..ChartVm::default()
    };
    if out.kind != "pie" {
        let (lo, hi) = extent(&out);
        let (y_min, y_max, step) = nice_scale(lo, hi);
        out.y_min = y_min;
        out.y_max = y_max;
        let tick_decimals = decimals_of(step);
        let mut v = y_min;
        while v <= y_max + step / 2.0 {
            out.ticks.push(ChartTickVm {
                value: v,
                label: written(v, tick_decimals, &prefix, &suffix),
            });
            v += step;
        }
    }
    out
}

/// The shade of the i-th series or slice.
pub(super) fn shade(i: usize) -> u32 {
    u32::try_from(i).map_or(1, |i| i % SHADES + 1)
}

/// The lowest and highest value the axis shows: stacked values add up, and bars and areas start at zero.
fn extent(c: &ChartVm) -> (f64, f64) {
    let mut lo = f64::INFINITY;
    let mut hi = f64::NEG_INFINITY;
    if c.stacked {
        for i in 0..c.labels.len() {
            let (mut up, mut down) = (0.0, 0.0);
            for s in &c.series {
                match s.values.get(i).copied().flatten() {
                    Some(x) if x >= 0.0 => up += x,
                    Some(x) => down += x,
                    None => {}
                }
            }
            hi = hi.max(up);
            lo = lo.min(down);
        }
    } else {
        for x in c.series.iter().flat_map(|s| s.values.iter().flatten()) {
            lo = lo.min(*x);
            hi = hi.max(*x);
        }
    }
    if !lo.is_finite() || !hi.is_finite() {
        return (0.0, 1.0);
    }
    let from_zero = c.kind != "line" || (lo >= 0.0 && lo <= hi / 2.0);
    if from_zero {
        lo = lo.min(0.0);
        hi = hi.max(0.0);
    }
    (lo, hi)
}

/// A scale over lo..hi in round steps of 1, 2, 2.5 or 5 times a power of ten, about five ticks.
pub(super) fn nice_scale(lo: f64, hi: f64) -> (f64, f64, f64) {
    let (lo, hi) = if (hi - lo).abs() < f64::EPSILON {
        if lo == 0.0 {
            (0.0, 1.0)
        } else {
            (lo.min(0.0), hi.max(0.0) + lo.abs() * 0.1)
        }
    } else {
        (lo, hi)
    };
    let rough = (hi - lo) / 4.0;
    let power = 10f64.powf(rough.log10().floor());
    let step = [1.0, 2.0, 2.5, 5.0, 10.0]
        .iter()
        .map(|k| k * power)
        .find(|s| *s >= rough)
        .unwrap_or(10.0 * power);
    ((lo / step).floor() * step, (hi / step).ceil() * step, step)
}

/// How many decimals x needs as it is shortest written, at most three.
fn decimals_of(x: f64) -> usize {
    let s = format!("{}", (x * 1000.0).round() / 1000.0);
    s.split_once('.').map_or(0, |(_, d)| d.len().min(3))
}

/// A value as a chart shows it: its decimals, a minus sign, the chart's prefix and suffix.
pub(super) fn written(x: f64, decimals: usize, prefix: &str, suffix: &str) -> String {
    let body = format!("{:.*}", decimals, x.abs());
    let sign = if x < 0.0 && body.chars().any(|c| c.is_ascii_digit() && c != '0') {
        "−"
    } else {
        ""
    };
    format!("{sign}{prefix}{body}{suffix}")
}
