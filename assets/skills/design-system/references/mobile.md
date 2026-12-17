# Phone design guide

Read this when the recorded phone policy is `app` or `responsive`, before
drawing any screen that will be used on a phone. A phone screen is designed for
the phone; it is not the desktop screen made narrower.

- `app`: native-feeling structure and measures for iOS and Android.
- `responsive`: one web look on every phone. The navigation, touch, state and
  review rules still apply; the per-platform chrome does not.

In apps for daily work and in dashboards this guide outranks
`design-taste-frontend-v1` and similar taste skills: no asymmetric grids,
decorative motion or showcase layouts on the phone. `emil-design-eng` may still
refine transitions and press feedback.

## Before drawing

1. Read the knowledge base and specs first. For each role, find what each role
   does on entry, what it must see first, what it decides there, how often it
   uses the screen and what can stay hidden. Ask the user only what is missing.
2. Propose the phone navigation map per role and wait for approval:

   | Role | Tabs (most used first) | Inside `More` | Pushed details | Sheets |
   |---|---|---|---|---|

## Navigation by platform

Three to five top-level destinations in a bottom bar (Material states 3–5).
Use `More`, as a full screen and never a popup menu, only when a role has more
sections than fit: then show the most used ones plus `More`. Apple advises
avoiding overflow tabs, so first try to merge or demote sections. A role with
one or two destinations needs no bottom bar.

No sidebar, hamburger drawer or top menu of links as the main navigation.

| | iOS | Android |
|---|---|---|
| Top | Large title that collapses into a centered one; `‹ Parent` back | Top app bar with left-aligned title; arrow back |
| Bottom bar | Translucent, above the home indicator | Tonal bar; pill indicator behind the active icon |
| Lists | Inset grouped, hairline separators, chevron | Rounded groups with small gaps, no chevron |
| Press feedback | Row highlight, slight scale on tabs and buttons | Ripple from the touch point |
| Detail | Slides in from the right | Fades and shifts in |

Account and settings open from an avatar or from `More`. A detail is pushed
over the current tab; choosing or confirming opens a bottom sheet.

## Content

- Lists of rows, grouped under short labels. A table becomes a list: primary
  value, one secondary line, chevron or status; the rest goes to the detail.
- Do not wrap everything in cards. A card is for a distinct object, not for
  every block of text.
- One primary action per screen, within thumb reach.
  A floating button is an Android pattern: on iOS use a top bar action or a
  full-width button. Neither may cover a row or its status.
- Use realistic data: plausible names, numbers, dates, long values and counts.
  Never lorem ipsum or "Item 1". Mark invented data as example data.

## Touch, safe areas and keyboard

- Targets at least 44×44 pt on iOS and 48×48 dp on Android, separated by 8 dp
  or more (Material 3 accessibility guidance, which also gives 44×44 pt for
  iOS). 24×24 CSS px is the WCAG 2.2 AA floor, not a design goal.
- `viewport-fit=cover` plus `env(safe-area-inset-*)`. Nothing tappable or
  readable sits under the status area, notch, home indicator or bottom bar; the
  scroll area gets bottom padding as tall as the bar.
- Use `100dvh`, inputs of 16px or more (avoids zoom on focus), the right
  `type`, `inputmode`, `autocomplete` and `enterkeyhint`, and keep the focused
  field and the primary button visible with the keyboard open.
- No hover-only behavior. No horizontal scroll of the page.
- Web implementation: `touch-action: manipulation`, transparent tap highlight
  with an own pressed state, `overscroll-behavior` contained, no text selection
  on controls.

## Sheets and gestures

- Bottom sheet with grab handle and scrim for choosing, filtering and
  confirming; it closes by scrim tap or an explicit button. Destructive actions
  are named and offer cancel.
- Never require a gesture: every swipe has a visible control.
- Do not reimplement the system back gesture. Route pushed screens and sheets
  through browser history (or the native navigator) so the system back gesture
  and Android back button close them.

## Screen states

For each screen show the states that can happen: loading, empty (say what goes
there and the next step), error (what failed and how to retry), offline, no
permission or role, and success feedback. Make them selectable in the mockup.

## Type and measures

- `app`: use the device font (`system-ui` stack) on phones and put platform
  values in `tokens.css` under `:root[data-platform="ios"]` and
  `[data-platform="android"]`. Brand color stays; brand fonts stay on desktop.
- Body text: iOS 17 pt by default and never under 11 pt (Apple HIG,
  Typography); Android 16 sp (unconfirmed). Secondary text stays readable
  without zoom.
- Android navigation indicator: 56×32 dp. Navigation bar container: 64 dp, or
  80 dp for the tall baseline bar (Material 3 component tokens, version 41.1.19).
  The other bar heights in the base shell are a starting point, not a platform
  rule.

Sources: Apple Human Interface Guidelines (buttons, tab bars, typography,
sheets), Material 3 (accessibility designing, navigation bar and its
component tokens, bottom sheet), WCAG 2.2 success criterion 2.5.8. Values
marked (unconfirmed) were not found there; do not present them as official.

## Self-review before presenting

Open the mockup at 390×844, check both platforms, fix and check again. Do not
present while any of these is true:

- A desktop sidebar, hamburger menu or table is shown on the phone.
- Everything is boxed in cards, or the screen is the desktop one stacked.
- A target is smaller than the minimum.
- A bar, notch or keyboard covers content; the last row cannot be reached.
- There is horizontal scroll or clipped text.
- There is filler instead of realistic data.
- A tab, back button, sheet or state does not work.

With a browser tool, measure instead of judging by eye:

```js
(() => {
  const root = document.querySelector('.app') || document.body;
  const box = e => e.getBoundingClientRect();
  // 44 pt on iOS, 48 dp on Android; the 0.5 absorbs rounding.
  const min = document.documentElement.dataset.platform === 'android' ? 47.5 : 43.5;
  return {
    horizontalScroll: [...root.querySelectorAll('*'), document.documentElement]
      .filter(e => e.scrollWidth > e.clientWidth + 1 &&
        ['auto', 'scroll', 'visible'].includes(getComputedStyle(e).overflowX) &&
        e.clientWidth >= box(root).width - 40).map(e => e.className || e.tagName),
    smallTargets: [...root.querySelectorAll('button,a,input,select,[role=button]')]
      .filter(e => box(e).width && (box(e).width < min || box(e).height < min))
      .map(e => e.textContent.trim() || e.getAttribute('aria-label')),
  };
})()
```

Also scroll each screen to the end and confirm the last row clears the bar. On
iOS, scroll a long list and confirm the large title collapses into the bar: the
shell only does it once the content scrolls past 36 px, so a short list shows
no change.

## Presentation

1. Start from [mobile-shell.html](mobile-shell.html): copy it into the change's
   `mockups/`, replace its example navigation and content, and point its
   stylesheet at the project `tokens.css`. Restyle freely through tokens; keep
   its behaviors.
2. Deliver one navigable HTML file with an iOS / Android / Desktop selector (no
   selector between platforms under `responsive`). Before presenting, inline
   `tokens.css`, `brand.js` and images so the file works on its own.
3. Show captures of iOS and Android at 390×844, plus desktop at 1440×900. Say
   that the frame simulates the phone: fonts and system chrome differ on a real
   device, more so for native apps.
4. Offer to try it on the user's own phone: with their permission, serve only
   the mockups folder on the local network (for example
   `python -m http.server 8080 --bind 0.0.0.0 --directory <mockups>`), give the
   `http://<computer-ip>:8080/` address for the same Wi-Fi, warn that anyone on
   that network can read the folder while it runs, and stop it afterwards. A
   published preview offered by the client is an optional extra, never the only
   way.

## Desktop

These rules change the phone layout. Keep the desktop design as approved.
