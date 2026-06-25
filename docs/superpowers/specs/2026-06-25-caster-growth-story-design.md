# 캐스터 성장 중계 (Caster Growth Story) — 설계 문서

- 날짜: 2026-06-25
- 대상: `internal/growthtui` (YouTube 성장 스토리 TUI)
- 상태: 승인됨, 구현 계획 대기

## 1. 배경 / 문제

현재 성장 스토리는 `internal/youtube/story.go`의 `Analyze()`가 시리즈에서 사실
(피크, 최대 상승일 `BiggestJump`, 마일스톤, 성장률)을 추출하고,
`internal/growthtui/view.go`의 `storyBlock()`이 이를 건조한 영어 불릿 3줄로 보여준다.

```
Story
  • Peaked at 100K on Jun 02, 2026
  • Biggest day: +5.2K (May 01 → May 02)
  • Milestones: 1K Jan 02 · 2.5K Feb 14 · 5K Mar 20 ...
```

목표: 같은 사실을 **더 재미있게** 표현한다. 합의된 방향은 세 가지의 조합이다.

- **서사형 문장** — 흐름 있는 한 단락의 이야기.
- **톤/캐릭터** — 스포츠 **중계 캐스터** 목소리.
- **시각적 연출** — 인라인 이모지 + 마일스톤 여정 타임라인 + 핵심 숫자 색/굵기 강조.

명시적으로 제외: 게임/업적 요소, 톤 선택, 다국어 토글.
출력 언어는 **한국어** 고정(주변 UI 라벨 `Now`/`Growth`/`Range` 등은 영어 유지).

## 2. 목표 결과물

**Before → After**

```
🎤 중계
  자, 구독자 중계 들어갑니다! 1월 2일, 조용히 1,000명으로 출발했는데요—
  🔥 5월 1일, 하루 만에 +5.2K가 터집니다! 그리고 마침내 6월 2일,
  🏆 100K 돌파! 5개월 만에 +99K, 하루 평균 660명—이건 역대급입니다!

  🏁 1K ─▶ 2.5K ─▶ 5K ─▶ 10K ─▶ 25K ─▶ 50K ─▶ 🏆 100K
     1/2    2/14   3/20   3/31   4/15   4/28   6/2
```

색/굵기 강조는 핵심 숫자(`+5.2K`, `100K`, `+99K`)에만 적용한다. 터미널에는 글자
크기 개념이 없으므로 강조는 `lipgloss`의 굵게 + 밝은 색으로 표현한다(사실상 최대치).

## 3. 아키텍처

기존 코드의 "순수 로직 / 렌더링" 분리 패턴을 그대로 따른다. 분석 계층
(`internal/youtube`)은 **변경하지 않는다** — `Analyze()`가 이미 캐스터가 필요로
하는 모든 사실을 제공한다. 변경은 전부 표현 계층(`internal/growthtui`)에 한정되며
위험이 낮다.

### 3.1 신규: `internal/growthtui/narrate.go` (순수, lipgloss 없음)

캐스터 서사 생성을 순수 함수로 분리해 터미널 없이 단위 테스트 가능하게 한다.

- `narrate(st youtube.Story, m youtube.Metric) narration`
  - 캐스터 문장을 **구조화된 비트(beat) 목록**으로 반환한다. 각 비트는 일반
    텍스트 조각과, 어느 부분이 핵심 숫자(강조 대상)인지를 표현한다. 스타일링
    (색/굵기)은 view가 입힌다. narrate는 lipgloss를 import 하지 않는다.
  - 서사 골격(beats): ① 오프닝(출발 값·날짜) → ② 전환점(최대 상승
    `BiggestJump` 순간) → ③ 클라이맥스(최근 마일스톤/피크 돌파) → ④ 사인오프
    (총 성장 + 하루 평균 + 흥분도 형용사).
  - **흥분도(hype tier)**는 `st.GrowthPct`로 결정한다: 폭발적이면 "역대급!" 류,
    완만하면 차분, 하락이면 위로 톤. 골격은 같고 형용사·감탄사만 분기한다.
  - 한국어 지표명 맵: 구독자 / 조회수 / 영상 / 좋아요 / 댓글
    (`youtube.Metric` → 한국어 라벨).
- `timeline(st youtube.Story) timelineModel`
  - 마일스톤을 `🏁 … ─▶ 🏆` 여정 한 줄 + 날짜 한 줄로 표현한다.
  - 폭이 좁거나 마일스톤이 많으면 최근 N개만 보여준다(기존 `lastN` 재사용).
  - 마일스톤이 0개면 타임라인을 생략한다.

비트/타임라인의 구체 타입(`narration`, `timelineModel` 등)은 패키지 내부
(소문자) 타입으로 두어 외부 API를 늘리지 않는다.

### 3.2 수정: `internal/growthtui/view.go`

- `storyBlock()`을 다시 쓴다: `narrate()`와 `timeline()`을 호출해 lipgloss로 색·
  굵기를 입혀 렌더한다.
- 핵심 숫자 강조용 `hypeStyle`(굵게 + 밝은 색)을 스타일 묶음에 추가한다.
- 데이터가 2점 미만이면 기존 `Story.HasData()` 게이트로 폴백 메시지
  "🎤 아직 중계할 경기가 시작 안 됐어요"를 보여준다.

`cmd/growth.go`의 정적 출력과 인터랙티브 TUI 모두 `body() → storyBlock()`을
공유하므로 한 번 고치면 양쪽에 반영된다. `RenderStatic()` 경로도 동일하게 동작한다.

### 3.3 데이터 흐름

```
History.Series(metric)          (기존)
  → youtube.Analyze(series) → Story          (기존, 변경 없음)
    → growthtui.narrate(Story, metric) → narration   (신규, 순수)
    → growthtui.timeline(Story)        → timelineModel (신규, 순수)
      → storyBlock() 가 lipgloss 스타일 적용해 문자열 렌더  (수정)
```

## 4. 테스트 전략

신규: `internal/growthtui/narrate_test.go` — `narrate()`/`timeline()`는 순수
함수라 터미널 없이 검증한다.

- 폭발적 성장 Story → 문장에 한국어 지표명, 휴머나이즈된 숫자(`+5.2K`), 날짜,
  "역대급" 류 형용사가 포함되는지.
- 하락/정체 Story → 톤이 위로/차분으로 분기되는지(형용사 변화).
- 마일스톤 0개 / 다수 → 타임라인 생략 또는 truncation 동작.
- 짧은 시리즈(2점 미만) → 폴백 경로(스토리 비트 미생성).

기존 `internal/youtube/story_test.go`는 영향받지 않는다(분석 계층 무변경).
기존 `internal/growthtui/model_test.go`도 상태 전이만 검증하므로 영향 없음.

## 5. 비목표 (YAGNI)

- 톤 선택 플래그 — 없음(캐스터 고정).
- 다국어 토글 / `--lang` 플래그 — 없음(한국어 고정).
- 게임/업적/레벨/스트릭 요소 — 없음.
- 하이라이트 스파크라인 — 없음(선택되지 않음).
- `internal/youtube` 분석 계층 변경 — 없음.

## 6. 영향 받는 파일 요약

| 파일 | 변경 |
| --- | --- |
| `internal/growthtui/narrate.go` | 신규 — 순수 서사/타임라인 빌더 |
| `internal/growthtui/narrate_test.go` | 신규 — 단위 테스트 |
| `internal/growthtui/view.go` | 수정 — `storyBlock()` 재작성, `hypeStyle` 추가 |
