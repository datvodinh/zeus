"""A fresh broker from the `e2e/go` web stack, as `e2e/apple/Tests/Stack.swift` makes them, and the pictures' workspace."""

import json
import os
import re
import time
import urllib.request

from tool import ROOT, STACK, note, until

TESTS = ROOT / "e2e/apple/Tests"


def call(path, body=None, method="POST"):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(STACK + path, data=data, method=method, headers={"Content-Type": "application/json"})
    with urllib.request.urlopen(req, timeout=300) as res:
        return json.loads(res.read() or b"{}")


def text(name, where):
    """A `#\"\"\"` text of the UI tests, read from them so the two never drift."""
    return re.search(r'static let %s = #"""\n(.*?)\n\s*"""#' % name, (TESTS / where).read_text(), re.S).group(1)


class Broker:
    def __init__(self, owned=True):
        r = call("/broker", {"github": False, "codeHost": True, "args": []})
        self.id, self.url, self.setup = r["id"], r["url"], r.get("setupToken") or ""
        self.cookie = call(f"/broker/{self.id}/owner")["cookie"] if owned else ""

    def do(self, req):
        return call(f"/broker/{self.id}/do", req)

    def stop(self):
        try:
            call(f"/broker/{self.id}/stop")
        except OSError:
            pass

    def onboarded(self, **more):
        """Past its first-run pages."""
        now = self.do({"settingsGet": {}}).get("settings") or {}
        self.do({"settingsSet": {**now, **more, "onboarded": True}})

    def coordinator(self, script, **more):
        call(f"/broker/{self.id}/coordinator", {"scenario": script, **more})

    def project(self, name, look="", repository=""):
        """In a new repository of its own, or in one the code host already has."""
        self.coordinator('{"rules":[]}', keep=True)
        new = f"acme/{re.sub('[^a-z0-9]+', '-', name.lower())}-{os.urandom(3).hex()}"
        create = {"name": name, "avatar": look, "repository": repository or new, "makeRepository": not repository}
        made = self.do({"projectCreate": create})["project"]["project"]["id"]
        self.allow()
        return made

    def old(self, project, repos=()):
        """As a project from before one had a repository: none of its own, these in its list."""
        call(f"/broker/{self.id}/old-project", {"project": project, "repos": list(repos)})
        return project

    def allow(self):
        """Every project may always use every paired machine, so no board waits on asking."""
        call(f"/broker/{self.id}/allow")

    def machines(self):
        return (self.do({"machineList": {}}).get("machines") or {}).get("machines") or []

    def named(self, name):
        return next((m for m in self.machines() if m.get("name") == name), None)

    def code(self, name):
        return self.do({"setupCodeCreate": {"name": name, "role": "computer"}})["setupCode"]["code"]

    def join(self, code, name, script='{"rules":[]}', repos=(), screen=False, env=()):
        """A machine that ran the command. A code made without a name gives it this computer's own."""
        call(f"/broker/{self.id}/pair", {"code": code, "name": name, "scenario": script, "apps": [], "env": list(env), "commands": "",
                                          "repos": list(repos), "hostScreen": screen})

    def pair(self, code, name, script='{"rules":[]}', repos=(), screen=False, env=()):
        self.join(code, name, script, repos, screen, env)
        return until(f"{name} to pair", 20, lambda: self.named(name))["id"]

    def turn_away(self):
        """The machines that still wait for a yes are gone, so later pictures show the workspace as it was."""
        for m in self.machines():
            if m.get("status") == "pending":
                self.decide(m["id"], decision="revoke")

    def decide(self, machine, **change):
        """With the passkey confirmed, as the owner would."""
        call(f"/broker/{self.id}/stepup", {})
        self.do({"machineDecide": {"machine": machine, **change}})
        call(f"/broker/{self.id}/stepup", {"off": True})

    def machine(self, name, script, repos=(), screen=False, more=(), env=()):
        """A paired and approved machine with Claude Code, computer use and `more` agents."""
        mid = self.pair(self.code(name), name, script, repos, screen, env)
        self.decide(mid, decision="approve", harnesses=["claude-code", *more, "computer-use"])
        until(f"{name} to come online", 30, lambda: (self.named(name) or {}).get("online"))
        self.decide(mid, decision="update", hostScripts=True, **({"hostScreen": True} if screen else {}))
        self.allow()
        return mid

    def say(self, project, words):
        self.do({"chatSend": {"project": project, "text": words}})

    def threads(self, project):
        return (self.do({"threadList": {"project": project}}).get("threads") or {}).get("threads") or []


def world(broker):
    """What `Broker.world` seeds for the iPhone's and the iPad's pictures, from the same text; returns the projects' ids."""
    whole = text("world", "Shots/WorldScripts.swift")
    for name, lines in json.loads(whole)["texts"].items():
        whole = whole.replace(f'"@{name}"', json.dumps("\n".join(lines)))
    data = json.loads(whole)
    kinds = json.loads(text("worker", "Artifacts/ArtifactKindsTests.swift"))["rules"]
    worker = json.dumps({"rules": kinds + data["worker"]})
    broker.onboarded(maxParallelPerSubscription=12)
    ids = [broker.project(p["name"], p["look"], p.get("repository", "")) for p in data["projects"]]
    broker.coordinator(json.dumps({"rules": data["coordinator"]}))
    broker.machine("mac-studio", worker, ["acme/web"], screen=True)
    broker.machine("linux-02", worker, ["acme/web"], more=["codex"], env=["FAKE_CODEX_SIGNED_OUT=1"])
    for say in data["says"]:
        broker.say(ids[0], say["text"])
        time.sleep(say["wait"])
    call(f"/broker/{broker.id}/pull", data["pull"])
    for project, words in ((ids[1], "Which account pays?"), (ids[2], "Morning. What is new?")):
        broker.say(project, words)
    schedules(broker, ids, data["schedules"])
    for c in data["connections"]:
        key = c["name"].replace("-", "_").upper() + "_KEY"
        broker.do({"credentialSet": {"kind": "connection", "name": c["name"], "hosts": [c["host"]], "description": c["about"],
                                     "values": [{"key": key, "value": "e2e-not-a-secret-0001"}]}})
    broker.machine("windows-pc", worker)
    call(f"/broker/{broker.id}/machine/windows-pc/off", {})
    note(f"threads {[(t.get('title'), t.get('state')) for t in broker.threads(ids[0])]}")
    return ids


def schedules(broker, ids, all_):
    zone = re.split(r"/zoneinfo[^/]*/", os.path.realpath("/etc/localtime"))[-1]
    scripts = []
    for s in all_:
        fields = {k: v for k, v in s.items() if k != "in"}
        base = {"project": ids[s["in"]], "tz": zone, "timeoutS": 600, "notify": "on_failure"}
        made = broker.do({"scheduleSet": {"schedule": {**base, **fields}}})
        if s["kind"] == "script":
            scripts.append(made["schedule"]["id"])
    for _ in range(3):
        for one in scripts:
            broker.do({"scheduleAct": {"id": one, "action": "run_now"}})
            time.sleep(0.8)
