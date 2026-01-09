# Bug: Multi-select elicitation UI not detected as waiting state

## Summary

When Claude Code displays a multi-select question UI (AskUserQuestion tool), the daemon incorrectly reports `thinking` instead of `waiting_for_elicitation`.

## Reproduction

1. Start a Claude Code session tracked by claude-tracker
2. Trigger a multi-select question, e.g.: "Can you ask me a question with multiple answers?"
3. Observe the UI shows:
   ```
   Which features would you like to explore?

   > 1. [ ] Option A
     2. [ ] Option B
     ...

   Enter to select · Tab/Arrow keys to navigate · Esc to cancel
   ```
4. Run `claude-tracker list` - reports `thinking` instead of `waiting_for_elicitation`

## Expected Behavior

State should be `waiting_for_elicitation` (maps to amber icon in TermDock)

## Actual Behavior

State is `thinking` (maps to blue icon in TermDock)

## Terminal Output Sample

```
────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────────
<-  [ ] Features  [x] Submit  ->

Which features would you like to explore in claude-tracker?

> 1. [ ] Session management
     Creating, listing, and managing tracked sessions
  2. [ ] State detection
     How tmux pane inspection detects thinking, approval, etc.
  ...

Enter to select · Tab/Arrow keys to navigate · Esc to cancel
```

## Likely Fix

Add pattern detection for the elicitation UI footer:
- `Enter to select`
- `Tab/Arrow keys to navigate`
- `Esc to cancel`

These patterns indicate the user needs to make a selection, so state should be `waiting_for_elicitation`.

## Impact

TermDock shows blue (processing) instead of amber (needs input), making it hard to identify which sessions need attention.
