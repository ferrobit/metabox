# UI guidelines

Rules for the metabox web UI (`web/`). The look follows VS Code. Every new or changed
element must use the tokens below; a value that is not in this file is a bug.

Sources: VS Code design philosophy and CSS layout skills (microsoft/vscode), Fluent 2
layout, GNOME HIG layout, Visual Studio control patterns, Atlassian spacing. Values marked
*(project)* are our own choice where the sources give no number.

## 1. Spacing

- Base unit: 4px. Allowed values for padding, margin and gap:
  `0 2 4 6 8 12 16 20 24 32 40`. Snap anything else (3, 5, 7, 10, 14) to the nearest step.
- 2 and 6 are only for icon padding and optical alignment.
- Use by role, not by eye:

| Role | Value |
|---|---|
| Icon to its text, items inside a toolbar | 4 |
| Label to its control (horizontal), related controls in a row | 8 |
| Control padding (horizontal), list row padding | 8 |
| Between fields of a form (vertical) | 12 |
| Dialog and panel padding | 16 |
| Between groups / sections | 24 |
| Dialog buttons from the content above | 16 |

- Group with whitespace, not with frames. Indent subordinate controls by 16.
- Keep the number of alignment lines low: in a form all labels share one left edge and
  all controls share one left edge.

## 2. Sizes

| Element | Height | Notes |
|---|---|---|
| Button, text input, select, date input | 26 | one height for all form controls *(project)* |
| Compact control (toolbar input, inline select) | 22 | *(project)* |
| Icon button | 22 x 22 | icon 16 |
| List / tree / table row | 22 | *(project, VS Code lists)* |
| Tab bar / part title | 35 | VS Code part title |
| Title bar | 32 | |
| Status bar | 22 | |
| Activity bar button | 48 x 48 | icon 24 |

- A button and an input that stand in one row have the same height, always.
- Button width: at least 72 for text buttons, otherwise text + 2 x 12 padding.
- Inputs size to the expected content, not to the window. Full width only for paths.
- Border: 1px everywhere. Focus ring: 1px accent outline, `:focus-visible` only.

## 3. Corner radius

| Tier | Radius | Where |
|---|---|---|
| Control | 4 | buttons, inputs, selects, list rows, tabs, badges |
| Inner | 6 | cards and containers inside a surface |
| Outer | 8 | menus, dialogs, popups, panels (dock groups) |
| Pill | height / 2 | counters, chips |

Never mix tiers inside one component and never use other radii.

## 4. Typography

- Font: system UI 13px for everything by default; monospace 12px for numbers, prices,
  times, paths and code.
- Ramp: 26 (page title), 18 (dialog title), 13 semibold (section heading), 13 (body),
  12 (secondary, hints, table header), 11 (badges, captions).
- Weights: 400 and 600 only.
- Line height 1.4. Numbers in tables use `font-variant-numeric: tabular-nums` and are
  right-aligned.
- Casing: Title Case for commands, menu items and buttons; sentence case for labels,
  hints and messages. Labels of fields end without a colon when they sit above the field.

## 5. Icons

- 16px for actions and list items, 12px only inside dense rows, 24px only in the
  activity bar. 14px is a bug.
- One stroke style (1.5px line icons). Color from text color, never hard-coded, except
  semantic accents (provider, symbol).
- Prefer a text label to a lone icon. Every icon-only button has a tooltip with its name
  and shortcut.

## 6. Buttons and dialogs

- Dialog layout: title, content, then the button row at the bottom right.
- Order in the button row (left to right): secondary actions, then Cancel, then the
  primary action last (rightmost). Exactly one primary button per dialog.
- The primary button is filled with the accent color; all others are neutral.
- Destructive primary actions use the error color and a verb ("Delete Provider").
- Button text is a verb or verb phrase, at most two words: "Import", "Create", "Close".
- Enter triggers the primary button, Escape triggers Cancel/Close.
- Dialog width from a fixed set: 440 (simple form), 620 (wide), 960 (huge).
- Disabled controls keep their size and use opacity 0.45.

## 7. Forms

- Label above the control (stacked) in dialogs; label left of the control only in
  toolbars. Gap 4 (stacked) or 8 (inline).
- Hint text under the control, 12px muted, gap 4.
- Error text under the control in the error color, replacing the hint.
- A "Browse" button follows its field directly in the same row.
- Check boxes and radio buttons align to the first text line, gap 8 to their label.

## 8. Lists, trees, tables

- Row height 22, selection spans the full row width, hover uses the hover color.
- Tree indent 16 per level; chevron 16, icon 16, gap 4.
- Tables: sticky header, header 12px semibold muted, cells padding 4 x 8, numbers right.
- Truncate long text with `overflow: hidden; white-space: nowrap; text-overflow: ellipsis`
  plus `min-width: 0` on flex children, and show the full text in a tooltip.

## 9. Color

- Use theme variables only (`--text`, `--muted`, `--border`, `--hover`, `--selected`,
  `--mb-accent`, `--error-color`, ...). No hex values in component CSS.
- Accent is for focus, primary buttons, the active activity-bar item and progress.
  Not for tabs, menus or selection backgrounds (those are neutral grey).
- Menus and popups use the title bar background.

## 10. Implementation rules

- Put sizes into CSS custom properties in one place (`web/workbench.css`):
  `--space-*`, `--control-height`, `--control-height-compact`, `--radius-control`,
  `--radius-inner`, `--radius-outer`. Components reference the variables, never numbers.
- One shared class per control kind: `.button`, `.button.primary`, `.input`, `.select`,
  `.icon-button`. Do not style controls per dialog.
- Do not add new `!important`.
- Check every change at 100% and 125% zoom and in a light and a dark theme.

## Review checklist

1. All controls in a row have the same height.
2. Every spacing value is on the ramp.
3. Radius matches the tier of the element.
4. One primary button, at the right end of the button row.
5. Labels share one alignment line.
6. No icon is 14px; every icon-only button has a tooltip.
7. No hard-coded color in component CSS.
