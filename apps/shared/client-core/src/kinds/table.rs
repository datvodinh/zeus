use serde_json::{Map, Value};

use super::{chart, list, short, text_of};
use crate::view::{TableColumnVm, TableRowVm, TableVm};

/// A row's anchor holds at most this much of its first cell.
const KEY_MAX: usize = 120;

struct Column {
    label: String,
    prefix: String,
    suffix: String,
    decimals: Option<usize>,
}

/// A table from table.json: each cell written as its column says, numbers at the end of the cell.
pub(super) fn from_json(root: &Map<String, Value>) -> TableVm {
    let cols: Vec<Column> = list(root, "columns")
        .iter()
        .filter_map(Value::as_object)
        .map(|c| Column {
            label: text_of(c, "label"),
            prefix: text_of(c, "prefix"),
            suffix: text_of(c, "suffix"),
            decimals: c
                .get("decimals")
                .and_then(Value::as_u64)
                .and_then(|d| usize::try_from(d.min(6)).ok()),
        })
        .collect();
    let rows: Vec<&Vec<Value>> = list(root, "rows")
        .iter()
        .filter_map(Value::as_array)
        .collect();
    let numeric: Vec<bool> = (0..cols.len())
        .map(|j| {
            let mut any = false;
            let all = rows.iter().all(|r| match r.get(j) {
                Some(Value::Number(_)) => {
                    any = true;
                    true
                }
                Some(Value::Null) | None => true,
                Some(_) => false,
            });
            all && any
        })
        .collect();
    let rows = rows
        .into_iter()
        .map(|r| {
            let key = r.first().map_or_default(raw);
            let cells = cols
                .iter()
                .enumerate()
                .map(|(j, c)| cell(r.get(j), c))
                .collect();
            row(&key, cells)
        })
        .collect();
    TableVm {
        columns: cols
            .into_iter()
            .zip(numeric)
            .map(|(c, numeric)| TableColumnVm {
                label: c.label,
                numeric,
            })
            .collect(),
        rows,
    }
}

fn row(key: &str, cells: Vec<String>) -> TableRowVm {
    let key: String = key.chars().take(KEY_MAX).collect();
    TableRowVm {
        anchor: format!("row:{key}"),
        label: format!("Row · {}", short(&key, 40)),
        cells,
    }
}

/// A cell as its value reads, for the row's key.
fn raw(v: &Value) -> String {
    match v {
        Value::String(s) => s.clone(),
        Value::Null => String::new(),
        other => other.to_string(),
    }
}

fn cell(v: Option<&Value>, c: &Column) -> String {
    match v {
        Some(Value::Number(n)) => {
            let x = n.as_f64().unwrap_or_default();
            c.decimals.map_or_else(
                || format!("{}{}{}", c.prefix, n, c.suffix),
                |d| chart::written(x, d, &c.prefix, &c.suffix),
            )
        }
        Some(Value::Bool(b)) => if *b { "Yes" } else { "No" }.to_owned(),
        Some(Value::String(s)) => s.clone(),
        _ => String::new(),
    }
}

/// A table from CSV: the first line names the columns, and a column whose every cell reads as a number is numeric.
pub(super) fn from_csv(text: &str) -> Result<TableVm, String> {
    let mut records = parse_csv(text)?;
    if records.is_empty() {
        return Err("the CSV has no first line naming its columns".to_owned());
    }
    let head = records.remove(0);
    let numeric: Vec<bool> = (0..head.len())
        .map(|j| {
            let cells: Vec<&str> = records
                .iter()
                .filter_map(|r| r.get(j))
                .map(String::as_str)
                .filter(|s| !s.trim().is_empty())
                .collect();
            !cells.is_empty() && cells.iter().all(|s| s.trim().parse::<f64>().is_ok())
        })
        .collect();
    let rows = records
        .into_iter()
        .filter(|r| !(r.len() == 1 && r[0].is_empty()))
        .map(|r| {
            let key = r.first().cloned().unwrap_or_default();
            row(
                &key,
                (0..head.len())
                    .map(|j| r.get(j).cloned().unwrap_or_default())
                    .collect(),
            )
        })
        .collect();
    Ok(TableVm {
        columns: head
            .into_iter()
            .zip(numeric)
            .map(|(label, numeric)| TableColumnVm { label, numeric })
            .collect(),
        rows,
    })
}

/// RFC 4180 records: commas between cells, or tabs when the first line has one, and quotes around a cell that holds
/// one of them, a quote or a line break.
fn parse_csv(text: &str) -> Result<Vec<Vec<String>>, String> {
    let first = text.lines().next().unwrap_or_default();
    let cut = if first.contains('\t') { '\t' } else { ',' };
    let mut out = Vec::new();
    let mut rec = Vec::new();
    let mut cell = String::new();
    let mut quoted = false;
    let mut chars = text.trim_start_matches('\u{feff}').chars().peekable();
    while let Some(ch) = chars.next() {
        match (quoted, ch) {
            (true, '"') if chars.peek() == Some(&'"') => {
                cell.push('"');
                chars.next();
            }
            (true, '"') => quoted = false,
            (false, '"') if cell.is_empty() => quoted = true,
            (false, c) if c == cut => rec.push(std::mem::take(&mut cell)),
            (false, '\r') => {}
            (false, '\n') => {
                rec.push(std::mem::take(&mut cell));
                out.push(std::mem::take(&mut rec));
            }
            (_, c) => cell.push(c),
        }
    }
    if quoted {
        return Err("the CSV ends inside a quoted cell".to_owned());
    }
    if !cell.is_empty() || !rec.is_empty() {
        rec.push(cell);
        out.push(rec);
    }
    Ok(out)
}
