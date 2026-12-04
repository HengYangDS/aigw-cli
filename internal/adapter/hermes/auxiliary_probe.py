"""AIGW's probe of one Hermes auxiliary slot.

AIGW's Hermes verification runs this program as `<interpreter> -I -c <program>` in its disposable home, with
AIGW_HERMES_AUXILIARY_PROBE holding the checkout and the task as JSON. The input travels in the environment because
Hermes's start-up reads the arguments as a Hermes command and may re-execute the process. The program starts as
Hermes's entry points start, makes one request through Hermes's auxiliary client in the shape of smart approval's,
and prints one JSON line: the route that served the request, whether a fallback answered, Hermes's reason for it,
whether the answer carries the marker, and the class of an exception. It prints no answer, error text or credential.
"""

import json
import os
import sys

MARKER = "AIGW_AUX_OK"

probe = json.loads(os.environ["AIGW_HERMES_AUXILIARY_PROBE"])
for name in ("PYTHONHOME", "PYTHONPATH", "VIRTUAL_ENV"):
    os.environ.pop(name, None)
sys.path.insert(0, probe["checkout"])

import hermes_bootstrap  # noqa: F401  Hermes's start-up, as every entry point runs it
from agent.auxiliary_client import call_llm
from agent.auxiliary_task_config import _get_auxiliary_task_config


def reasoning(task):
    """Thinking off, as smart approval sets it, unless the operator set reasoning for the task."""
    config = _get_auxiliary_task_config(task)
    extra_body = config.get("extra_body")
    if config.get("reasoning_effort") not in (None, "") or (
        isinstance(extra_body, dict) and "reasoning" in extra_body
    ):
        return None
    return {"enabled": False}


route = {}
report = {"answered": False, "error": ""}
try:
    response = call_llm(
        task=probe["task"],
        temperature=0,
        max_tokens=16,
        reasoning_config=reasoning(probe["task"]),
        route_info=route,
        messages=[
            {"role": "system", "content": "You answer verification requests."},
            {"role": "user", "content": "Reply with exactly " + MARKER + "."},
        ],
    )
    report["answered"] = MARKER in (response.choices[0].message.content or "")
except Exception as exc:  # noqa: BLE001  the class alone is reported
    report["error"] = type(exc).__name__
report.update(
    provider=str(route.get("provider") or ""),
    model=str(route.get("model") or ""),
    fell_back=bool(route.get("fallback_label")),
    reason=str(route.get("failure") or "").split(":", 1)[0].strip(),
)
print(json.dumps(report))
