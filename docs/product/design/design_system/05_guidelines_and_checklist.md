# Guidelines and checklist

## Building a screen

The web app is the model: it is written from these pages, and the Apple apps follow it screen by screen. A new screen
is one page of the interaction contract, a look at the web and at the iPhone, iPad and Mac.

### Apple apps

- Build from the design system's parts (`apps/apple/Shared/Sources/DesignSystem`; the list is in
  `apps/apple/README.md`, Look): `Page` with `.bar(BarName(...))`, `Rows` with `Cell`, `PickCell` and `ToggleCell`,
  the button styles `.main`, `.quiet`, `.bare` and `.danger`, `RoundButton`, `Segments`, `SheetPage`, `Nothing`, `Face`.
- Words are `.words(.body)`, colors `Theme.*`, sizes and corners `Kit.now`, or `Kit.pick(phone, pad:, mac:)` where the
  three differ. Motion is `.travel`, `.settle`, `.snap` or `.fade`.
- Never write `.white`, `.black`, `Color(red:)`, a hex value or a fixed font. SwiftLint (`theme_colors_only`) and
  `mise run lint colors` refuse it.
- One view draws all three sizes. The phone's and the desk's shells (`App/Phone`, `App/Desk`, `App/Mac`) decide where a
  page stands; a page asks `barPlace` and `ground`, never the device.

### Web app and desktop shell

- Parts come from `@app/ui` and from `apps/pwa/app/src/components`; styles are the classes in
  `apps/pwa/packages/ui/src/styles` and `apps/pwa/app/src/app/styles`.
- Colors are the CSS variables of `styles/theme.css`, sizes those of `styles/sizes.css`, motion `--travel`, `--settle`,
  `--snap` and `--fade`. Never a hex value, `rgb(...)` or a time of its own in a component.
- The desk's rules are under `[data-desk]`. Look at a page at 1360, 1000 and 390 px.

### Both

- A screen that is not in these pages gets an HTML prototype first, reviewed before app code
  ([framework](../../../projects/framework.md#stage-2-design)).
- A change to a token, a look or a part's name is one pull request: edit `design/`, run `mise run gen`, update every
  platform.
- A change to what a screen holds or to its states is a change to `docs/product/interaction-contract.md` first.

## Do and don't

| Do | Don't |
| --- | --- |
| Tell surfaces apart by their gray, and the parts of a window by the one thin line | Draw a border, a divider box or a gap |
| Let Mochi say what is going on, while it goes on | Use a spinner, dots, a colored tag or a status icon, or leave Mochi beside work that is done |
| Give a card that suggests something an x, and remember it | Bring back what you closed |
| Show a decision in the Inbox and where it was asked | Repeat it on another page, in a list or as a banner |
| Use the accent for what is yours and for the one main button | Use it for a state, a link or a second button |
| Keep red for what failed or removes | Color a pull request, a diff, a chart or a tag |
| Write a row, a menu and a button in words | Put an icon beside a label, or on a tile, a disc or a circle |
| Put the message box on glass, and on a phone and an iPad the bars and the tabs | Put content on glass, or a band behind glass |
| End what scrolls at the header's line in a window for a pointer | Blur, dim or fade it there |
| Do it at once and offer Undo | Ask "Are you sure?" for something that can be taken back |
| Let the pressed button say what happened | Show a message elsewhere on the screen |
| Use gray blocks while a page loads | Let a row, a message or a bar move when data arrives |
| Use the platform's tab bar, sheets, menus and window buttons | Draw your own on Apple |
| Write times as the device does | Fix a 24-hour or a 12-hour clock |
| Name the machine in a thread's bar, agents in the model picker, both in Machines | Name one in a conversation or a list of threads |

## Checklist before review

- [ ] The screen is right in dark and in light, on a phone, an iPad's desk and the pointer desk.
- [ ] No color, corner, time or font is written in the screen; `mise run lint colors` passes.
- [ ] One main button at most.
- [ ] No helper text, no borders, no icon beside a label.
- [ ] Loading, empty, offline and failed states exist ([states](06_interaction_and_states.md#screen-states)).
- [ ] What can be taken back has Undo; what can't asks once, with your passkey where the contract says so.
- [ ] Every card that suggests something can be closed, on every device at once.
- [ ] Nothing moves when live data arrives, when a row opens, or when the appearance changes.
- [ ] It holds at the largest text size: nothing clipped, a pair of answers stacks.
- [ ] Under Reduce Motion nothing travels and Mochi holds still.
- [ ] VoiceOver and the keyboard reach everything a finger and a pointer do.
- [ ] New shared parts are in the table of [Components](04_components_and_assets.md#the-component-set).
- [ ] The e2e test that drives the screen ships with it.
