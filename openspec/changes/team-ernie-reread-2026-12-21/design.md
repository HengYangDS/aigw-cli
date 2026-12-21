# Design: ERNIE 5.1 Window Re-read, 2026-12-21

## Context

`docs/research/provider-model-qualification.md` holds one dated section per reading, newest first. Its
"November 22: context windows below the default" section names the Baidu Qianfan model list as the source of
ERNIE 5.1's declared 128,000 tokens and records that Baidu's figure was read as raw page text. On December 21 the
other declared families' vendor pages were read again and the Baidu page answered no data to the built-in fetch
within 30 seconds; read through Jina Reader, its table lists ERNIE 5.1 (`ernie-5.1`) with a context length of
128k, a maximum input of 119k and a maximum output of [1, 65536] tokens.

## Goals / Non-Goals

**Goals:**

- The qualification evidence records the December 21 re-read beside the November 22 record it confirms.

**Non-Goals:**

- Changing the declared window, the curation declaration or the shipped team file.
- Re-reading any other vendor page.

## Decisions

### Record the re-read as a new dated section

The November 22 section is a dated record of that day and stays as written; the document's convention is a new
section for a new reading, placed before the December 20 section because the document runs newest first. The
section names the page, the read method and the three figures, and states that the declared 128,000 stands.

### Name the read method and the same day's qualification

The November 22 section tells the reader how each figure was read (raw page text or a summarising relay), because
that distance from the page bears on the figure's weight. The December 21 section names Jina Reader for the same
reason. The installed AIGW 0.19.0 passed `aigw check codex --model aihubmix/ernie-5.1 --depth model` and
`tools/team qualify aihubmix/ernie-5.1` at the client depth (Codex and Hermes, Responses, 2026-12-21T07:06:09Z)
the same day; the section records both so that the model's usability and its declared window are evidenced
together.

## Risks / Trade-offs

- [The page read through a reader could differ from the vendor's own page] → the reader returned the page's
  table text itself; the November 22 record also read Baidu's figure as raw page text and gives the same 128k.
- [A re-read records a point in time] → the section is dated and names the page; a later change to the vendor's
  figure would be recorded by another dated section.
