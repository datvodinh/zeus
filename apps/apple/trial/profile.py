"""Main-thread samples with their times, out of an Instruments Time Profiler recording.

    xctrace record --template 'Time Profiler' --attach <pid> --time-limit 12s --output scroll.trace
    xctrace export --input scroll.trace --xpath '/trace-toc/run/data/table[@schema="time-profile"]' --output scroll.xml
    python3 profile.py scroll.xml scroll.json
"""
import json
import sys
import xml.etree.ElementTree as ET

source, target = sys.argv[1:3]
by_id, names, index, samples = {}, [], {}, []


def real(e):
    if e is None:
        return None
    if "ref" in e.attrib:
        return by_id.get(e.attrib["ref"])
    return e


def remember(e):
    for one in e.iter():
        if "id" in one.attrib:
            by_id[one.attrib["id"]] = one


def number(name):
    if name not in index:
        index[name] = len(names)
        names.append(name)
    return index[name]


stacks = {}
for _, row in ET.iterparse(source, events=("end",)):
    if row.tag != "row":
        continue
    remember(row)
    thread = real(row.find("thread"))
    if thread is None or "Main Thread" not in thread.attrib.get("fmt", ""):
        continue
    time = real(row.find("sample-time"))
    trace = real(row.find("backtrace"))
    if trace is None:
        tagged = real(row.find("tagged-backtrace"))
        inner = real(tagged.find("backtrace")) if tagged is not None else None
        trace = inner if inner is not None else tagged
    if time is None or trace is None:
        continue
    frames = []
    for frame in trace.findall("frame"):
        frame = real(frame)
        if frame is None:
            continue
        binary = real(frame.find("binary"))
        where = binary.attrib.get("name", "") if binary is not None else ""
        frames.append(number(f"{frame.attrib.get('name', '?')} [{where}]"))
    key = tuple(frames)
    stacks.setdefault(key, len(stacks))
    samples.append([round(int(time.text) / 1e6, 3), stacks[key]])

json.dump({"names": names, "stacks": [list(k) for k in stacks], "samples": samples}, open(target, "w"))
print(len(samples), "samples of the main thread,", len(stacks), "stacks,", len(names), "names")
