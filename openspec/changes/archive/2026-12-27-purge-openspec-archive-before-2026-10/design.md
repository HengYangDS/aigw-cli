# Design

## Context

`openspec/changes/archive/` holds archived Changes named with the date they were archived. The
owner's instruction of 2026-12-27 keeps the archived Changes from 2026-10-01 onward and deletes
those before it. In this repository 134 directories dated 2026-08-01 to 2026-09-27
are the ones before the cut.

## Goals / Non-Goals

**Goals:**

- Only archived Changes dated 2026-10-01 or later remain under `openspec/changes/archive/`.
- No other tracked path changes unless a gate requires it.

**Non-Goals:**

- Rewriting Git history; the removed records stay recoverable from history.
- Editing the active Changes, the specs or the other archived Changes.

## Decisions

### 1. One deletion commit through a Lane

A Lane Change removes the 134 directories with `git rm -r` and passes the repository's
check, readiness and full proof before landing.

### 2. Cited archive paths stay unless a gate refuses them

Some documents, evidence files or tests name removed archive paths. They are historical records
or fixtures, so they stay unchanged unless a gate reports a broken reference; any repair is
confined to that gate's finding.

## Risks / Trade-offs

- A document or test that links to a removed archived path can break a reference gate -> fixed
  in the same Change if the check reports it.
