# Design

This file gives the rules for the UI: visual design, styling, components, interaction, accessibility, and motion. Write UI text as [WRITING.md](./WRITING.md#ui-text) describes. [ARCHITECTURE.md](./ARCHITECTURE.md#frontend) says where frontend code goes.

The interface is quiet, precise, technical, dense, and fast. It is a flat, near-black, almost grayscale UI with thin borders, small brightness steps, consistent geometry, and very short transitions. The content sits one small step darker than the chrome around it.

When this file does not cover a case, copy the closest existing pattern in the app. If no pattern fits, follow the description above and the [Design principles](#design-principles), and name the new pattern in the change summary.

## Design principles

Design the interface as one system. Take every value from a token, and judge every change against the full screen. These principles tell you how to apply the rules and how to decide cases that the rules do not cover. If a principle and a rule conflict, obey the rule.

1. Geometric harmony: Derive each radius, inset, border width, and proportion from adjacent elements. Use one radius for everything that sits on the page, and one for everything that floats over it.
2. Optical precision: Align to perceived edges and visual weight, not to bounding boxes. Center asymmetric glyphs optically. Align adjacent text on one baseline. Balance icon size and stroke against adjacent text.
3. System-wide consistency: Use one spacing scale, type scale, set of color roles, elevation order, radius scale, and motion set. A one-off value is a defect. Give a role the same appearance and behavior on all screens.
4. Intentional microdetails: Hairlines, separators, icon stroke, shadows, focus rings, and interaction states are part of the design. Fix each small inconsistency, because they accumulate.
5. Environmental harmony: Make the interface feel like a dense desktop tool, with desktop density, window chrome, and pointer and keyboard conventions. Do not use web page patterns, such as hero sections, oversized cards, gradients, or glass surfaces.
6. Refinement over decoration: Give each element a function. Do not add gradients, glows, blur, decorative illustration, or decorative shadows. Make hierarchy with weight, color step, spacing, and grouping.
7. Interaction craftsmanship: Show clear cause and effect. Give feedback immediately and in proportion to the action. A surface enters from its trigger and exits toward it.
8. Quality control: Inspect each change at the real window size and in a 2× screenshot, and complete the [Design checklist](#design-checklist).

Each component extends the system. Do not optimize one component at the cost of the full screen.

## Styling

The frontend uses Tailwind CSS 4. Markup carries utility classes. Stylesheets hold only the theme, global element styles, and shared building blocks.

- `frontend/src/styles/theme.css` defines the colors, fonts, text sizes, radius scale, shadows, easings, and animations as theme tokens. Spacing, sizes, opacity, z-index, and durations use the stock scales of Tailwind.
- `frontend/src/styles/base.css` holds global element styles, the `motion-safe` and `motion-reduce` variants, and the reduced-motion guard.
- `frontend/src/styles/components.css` defines the shared building blocks as `@utility` classes.
- `frontend/scripts/check-styles.ts` enforces these rules and lists every allowed value. It runs with the lint task. Do not work around it.
- `assets/icon.svg` is the editable source of the app icon. Regenerate `assets/icon.icns` from it when the icon changes.

Follow these rules for styles:

- Build from the [building blocks](#building-blocks) before you write new styles. If a part lacks a variant that you need, extend the part. Do not create a parallel style for the same role.
- Put a repeated group of utilities that defines a role into a Svelte component when it has structure, or into an `@utility` in `components.css` when it styles one element. Name a building block by its role, such as `list-row`, never by the feature that first used it.
- Keep the descendant rules of a building block inside `:where()`, so that a utility on an element overrides them.
- Style an element with utility classes in its `class` attribute. Write each class name in full, never built from parts, so that Tailwind can find it.
- Toggle classes with the array and object form of Svelte, such as `class={["list-row", selected && "selected"]}`.
- Do not write `<style>` blocks in components. Do not write arbitrary values such as `p-[13px]`, arbitrary properties such as `[mask:none]`, or arbitrary variants such as `[&>svg]:size-4`. Arbitrary values are allowed only inside `data-[…]` and `aria-[…]` variants.
- Pass only runtime values through inline styles, such as a sidebar width that the user drags. Set them with `style:` or as a CSS variable, and read a variable with the parenthesized form of Tailwind, such as `w-(--sidebar-width)`. Do not read theme variables this way, and do not write literal sizes, colors, or durations in `style`.
- Write `@utility` blocks with theme variables and `--spacing(n)`. Do not write raw colors, pixel values above 2px, or durations in stylesheets other than `theme.css` and `base.css`.
- Add a theme token only for a value that defines the design and that the stock scales cannot express. Name tokens by role.
- When TypeScript needs a token value, read it from the computed style. Do not repeat token values in TypeScript.
- Find elements in scripts through data attributes, never through class names, because utility classes change with the design.

## Embedded browser UI

The user must never see UI that looks or behaves like an exposed embedded browser. Everything that the frontend shows must look designed as part of the app.

- After the frontend is ready, keep every interaction inside the WebView UI. Native OS UI is acceptable only during startup, before the frontend can show its own UI, and for the file dialogs of the OS.
- Do not use `alert()`, `confirm()`, or `prompt()`. Use the dialogs and notifications of the app.
- Do not use the `title` attribute for tooltips. Use `data-tooltip`, which `lib/shared/Tooltip.svelte` renders. Set `data-tooltip-side` to choose the side, and `data-tooltip-strong` to bold one part of the text.
- Add `novalidate` to every `<form>`. Show validation errors in the app UI, not in browser validation popups.
- The default context menu is disabled for the whole app. Show a context menu only where a custom one exists, such as the account list.
- Use a standard HTML control only when it is styled to match the design. Replace a control that cannot be fully restyled.
- Interface text is not selectable, because `base.css` sets `user-select: none` on `body`. Add `select-text` to content that people copy, such as names, IDs, values, descriptions, and messages. `facts`, `detail-grid`, `text-block`, notices, and `empty-state` messages already allow it.
- Ctrl+A selects only inside the focused text field or read-only textbox.

## Layout and surfaces

- Design for a 1080px by 600px window at 100% display scaling, which is the default and the minimum window size. Check every layout change at this size, with the launch panel open at its default height.
- At the minimum size, the detail pane next to a default-width sidebar is about 830px wide. A profile shows one column there and adds its right-hand column from `@4xl`. Make tables and fixed-column grids fit that width. Hide or truncate lower-priority columns before you add horizontal scrolling.
- Use `bg-surface` for persistent chrome: the title bar, page tabs, sidebars, tool rails, and status strip. Use `bg-canvas` for the main content plane. Keep the step between them small, and separate regions mainly with borders.
- Use `bg-overlay` for dialogs, menus, popovers, and other floating surfaces, which sit one step above the content. Use `bg-raised` for compact opaque controls. Inputs have no fill of their own.
- Separate regions with a background step and a 1px border, not with large shadows. The lines get stronger with what they enclose: `border-line-subtle` between rows, sections, and shell regions, `border-line` around controls, and `border-line-strong` around floating surfaces, small images, and selected controls. Avoid bright outlines.
- Draw each line once. Two lines that touch or sit a few pixels apart read as one thick line, and two `border-line-subtle` lines on top of each other look brighter than the others. Let one of the two regions draw the line.
- Draw a full border only around something that the user can press or type in, an image, a badge, a notice, a scrolling list in a dialog, or a floating surface. Group information with a heading, space, and hairlines between rows. Do not box it into cards, tiles, or grids of cells.
- Start each row at the edge of its heading. A row that highlights under the pointer extends its fill past that edge: to the edges of the pane, or by 8px with `link-row`.
- Keep the shell flat. The title bar and every `tab-bar` are `h-9`, a `list-toolbar` and a docked bar are `h-10`, and the status strip is `h-6`. A page sidebar is 248px wide by default, so that its title fits a three-digit count beside four icon actions.
- Show each value once per screen. For example, do not show the same count in a sidebar header and in the status strip.
- Offer each destination and action once per screen. Do not add a button for a page that a tab already opens. A More actions menu leaves out what the profile already shows as a button, a tab, or a link. A context menu on a list row keeps every action, because the row is where the pointer is.
- A pane that changes its layout with container variants, such as `@4xl:grid-cols-3`, sits inside an element with `@container`, usually its scroll region. Without one, the wide layout never applies.
- On a wide pane, a profile shows its main sections in the left two thirds and its secondary facts in the right third, such as the Vault of an account.
- Only the content regions scroll, never the window. Make a scroll container `relative`, so that an absolutely positioned child, such as an `sr-only` live region, cannot overflow the window and let focus scroll the whole shell.

Accounts, Social, Groups, Games, Marketplace, and Logs Explorer share one page anatomy:

1. The page tabs sit below the title bar.
2. A resizable, collapsible sidebar on `bg-surface` holds a header row with the title, the count, and icon actions, then a search row and a list.
3. A detail pane on `bg-canvas` shows the selected item, or an `empty-state` when nothing is selected.
4. A status strip at the bottom shows context for the current selection.

Settings replaces the page tabs with a header that has a back button.

Every page works with one selected account:

- Social, Groups, Games, Marketplace, and Logs Explorer show the selected account in the account switcher at the left of the status strip, with its 16px avatar, display name, and username. Switch the account there. Do not add another account picker to a page.
- Accounts selects in its list, so its status strip has no account switcher.
- An account stays selected whenever the vault has one. The first account in the list is selected when nothing else is. When the Accounts page closes, a multiple selection keeps only the selected account that is highest in the list.

Stack floating layers in this order, from lowest to highest:

1. Page content: `z-0` to `z-10`, for sticky headers and overlapping parts of one component
2. Dialogs: `z-40`
3. The vault lock screen: `z-50`
4. Notifications: `z-50`, after the lock screen in the document, so that a failure shows above every dialog

Menus, context menus, dropdowns, and tooltips open in the top layer of the browser, above every layer in this list, so that nothing cuts them off. Position a menu with `placeMenuAtAnchor`, `placeMenuAtPoint`, or the `floatMenu` action from `transitions.ts`, which lift it automatically. Use `liftToTopLayer` for a floating surface that positions itself. Do not use `fixed` alone for a menu inside a scroll area, because `container-type` on an ancestor clips it.

## Typography

- Use Geist (`font-sans`) for interface text and for prose that people write, such as descriptions, shouts, and messages, also inside a text field.
- Use Geist Mono (`font-mono`) for technical text: IDs, versions, coordinates, character counts, paths, codes, and measurements. Headline numbers in `ProfileStats` stay in Geist.
- Bundle both fonts as local, normal-style WOFF2 variable fonts from the pinned release of Vercel, with weights 100 through 900. Preload Geist in `frontend/index.html`. Do not fetch fonts at runtime. Keep the pinned upstream sources in `THIRD_PARTY_NOTICES.md` and the font license in `THIRD_PARTY_LICENSES.txt`.
- Use the text scale: `text-2xs` (11px), `text-xs` (12px), `text-sm` (13px), `text-base` (15px), and `text-lg` (16px).
- Use `text-sm` for body text and list-row titles, and `text-xs` for controls, compact labels, and helper text. Use `text-2xs` for status-strip text, tooltips, badges, and compact technical text. Use `text-2xs` or `text-xs` monospace for technical text.
- Use `text-base font-semibold` for page, pane, and dialog titles. Use `text-sm font-semibold text-fg` for subheadings: sub-page titles, chat thread titles, and empty-state titles. Use `text-xs font-semibold text-fg-muted` for section headings inside a page or pane. Use `text-lg font-semibold` only for the name of the selected account or game in its detail header. Do not use other heading sizes.
- Use `font-normal` for body text. Use `font-medium` for buttons, menu items, control labels, selected navigation, and compact emphasis. Use `font-semibold` for headings, names, and strong labels. Use `font-bold` only for numeric count badges.
- Create hierarchy with weight, color, spacing, and grouping, not oversized text.

Text colors:

- Use `text-fg` for body text, names, and important labels.
- Use `text-fg-muted` for timestamps, helper text, metadata, and secondary labels.
- Use `text-fg-faint` for placeholders, inactive navigation, file paths, and tertiary information, only on `bg-deep`, `bg-surface`, `bg-canvas`, and `bg-overlay`. On raised, hover, and selected fills, use `text-fg-muted` or a stronger color.
- Use `text-fg-bright` sparingly, for the strongest emphasis.
- Do not use accent colors or opacity modifiers for text.

## Icons

- Use Phosphor icons when an appropriate icon exists. Import each icon as a single-weight raw SVG, such as `import gearIcon from "@phosphor-icons/core/regular/gear.svg?raw"`, and render it with `lib/shared/Icon.svelte`, such as `<Icon svg={gearIcon} size={16} aria-hidden="true" />`. Do not use barrel imports or an icon registry.
- Use the `regular` weight by default, `light` for title-bar controls, `bold` for compact checkbox marks, and `fill` for filled states such as favorites. Select the weight by its import path, such as `fill/star-fill.svg?raw`, and import each weight that you switch between. Do not override the SVG `fill` or stroke width.
- Use 16px icons by default in buttons, menu items, list rows, and fields.
- Use 14px icons in 24px controls, in tags, and next to 12px text. Use 12px icons next to 11px or smaller text. Use 11px icons for checkbox marks.
- Use 18px icons for title-bar controls and 28px icons for empty states.
- Use one icon for one meaning. Do not reuse the icon of a page for an unrelated action, and do not use a trash icon for an action that only clears input.
- Add `aria-hidden="true"` to decorative icons. Keep accessible names on icon-only controls and meaningful standalone icons.

## Spacing and geometry

- Use the 4px spacing scale: `1` (4px) for tight internal spacing, `2` (8px) for compact controls, `3` (12px) for row and group gaps, and `4` (16px) for larger internal padding.
- Inset the content of a page or pane by `3`, the same as a sidebar, so that neighboring regions share one left edge. Keep padding inside a surface between `3` and `5`, and use `4` to `6` between major content groups.
- Prefer `gap` over margins for rows and columns.
- Make every control 28px tall (`h-7`): buttons, text fields, dropdowns, segmented options, and menu rows, so that controls side by side line up. Use 24px (`size-6`) only for an icon action inside a line of text, a heading, or a badge.

Keep corners sharp. Use the radius scale:

- `rounded-sm` (2px): everything that sits on a page or inside a dialog, such as buttons, inputs, badges, images, and item tiles
- `rounded-md` (4px): everything that floats over the page: menus, popovers, dialogs, notifications, and tooltips
- `rounded-full`: status dots, route markers, radio buttons, and the preview of a profile picture, which Roblox shows as a circle
- No radius: a row, a tab, or a bar that touches the edges of its region, and a part that fills another control, such as the thumb of a switch or the fill of a progress bar

Do not use other radius values, and do not turn a control into a pill.

## Controls and states

Inputs:

- Style inputs as outlines: a transparent background, a 1px `border-line` border, `rounded-sm`, and `text-fg-faint` placeholders. On focus, use `border-line-focus`, which keeps a 3:1 contrast on every surface. The `field` building block does this.
- Draw the boundary of an unchecked checkbox, radio button, or switch track with `border-line-control`, which keeps a 3:1 contrast on every surface. The `checkbox`, `radio`, and `switch` building blocks do this.
- Give every text field a visible label. With a visible label, the field border may stay subtle.

Buttons:

- Style the primary button as the only light shape on the screen: a `bg-fg` fill with `text-canvas` text, and `bg-fg-bright` on hover. Use at most one primary button in a dialog, drawer, form, or empty state. On Accounts, the Launch button is the primary button, so the profile above it uses `button` and `button-warning`.
- Keep secondary buttons quiet: a transparent background, a `border-line` border, and `text-fg-muted` text. On hover, use `bg-hover` and `text-fg`.
- Give a button with words a border, and a lone icon none. An icon button keeps its border only when it belongs to the field beside it, such as the search button.
- Reserve `solid` and `on-solid` for checked checkboxes, count badges, and text selection. The primary button uses the softer `fg`.

Hover and selection:

- Keep hover and active feedback low contrast, with `bg-hover` and `bg-active`. Do not use large brightness changes, and do not replace hover states with shadows.
- Show a selection in one way for each kind of control: a bar on the left edge for a list, an underline for tabs, and a filled cell for a choice between two to four values that stay visible.
- Mark the selected row in a list with a 2px `accent` bar on the left edge that grows in, and a `bg-active` fill. The bar carries the selection. Keep the fill quieter than `bg-hover`, because a brighter fill makes the list heavy.
- When the pointer is over a selected row, show the `bg-hover` fill and keep the bar.
- Draw the selection bar the same way in every list, with `list-row`. A sidebar navigation list is a list too, and its `nav-item` rows draw the same bar. The bar must not shift the row content.
- Mark the selected tab with a 2px `accent` bar on its bottom edge, under its label, which the `tab` building block draws. Use it for every level of tabs. Do not separate tabs with borders.
- Mark the chosen option of a `segmented` control with a `bg-raised-hover` fill. Hairlines separate the options.
- Keep a tab row at the same position, height, and background on every page that shows it, so that it does not move when the user switches tabs.

Disabled and other states:

- Every interactive element has the hover, focus, disabled, loading, and error states that apply to it.
- Show a disabled control with `opacity-45` and `cursor-not-allowed`. Do not also change its colors. Base styles do this for disabled buttons. When the reason is not obvious, explain it in visible text near the control.
- When a control disables or removes itself, such as a Reset button or the last Undo, move the focus to the next relevant control, such as the selected tab. Otherwise the keyboard focus drops to the page.
- Keep a Copy button enabled after it copies. Confirm the copy in the button with a check icon that blooms in and the label "Copied", as the Launch button does.

Color:

- Keep the normal interface grayscale. Use `accent` and `accent-strong` only for indicators and badges, such as the selection bar, the tab bar, and filter counts.
- Use the success, warning, danger, and online status colors only to show meaning. Avoid large decorative status fills. Tint a surface or border with an opacity modifier, such as `border-danger/40` and `bg-danger/10`.
- Do not color an action by what it does, such as green for Join. Use semantic color on an action only when the action is destructive or needs a warning.
- Style inline code with the monospace font and the neutral `bg-fill` background. Do not color inline code like a link.

## Patterns

### Profiles

- Give each role the pattern that it has elsewhere:
    - `ProfileToolbar` for the tabs and the actions of a profile, in one row that stays at the top of every page of the profile
    - `ProfileHeader` for the picture, the name, and the lines below the name
    - `ProfileStats` for headline numbers
    - `CreatorByline` for a creator or owner
    - `facts` for details
- Order the actions of a profile the same everywhere: the actions that change Roblox, a divider, the actions that change the app, refresh, and More actions.
- Scroll only the content below `ProfileToolbar`, so that the tabs and the actions stay in place.
- Keep filters and choices that belong to one page of a profile out of `ProfileToolbar`, so that the tabs never lose room. Put them in a `list-toolbar` below it.
- Show the picture of a profile, a preview, or a details dialog at 96px (`size-24`).
- A row, a tile, or a link that stands for something with details, such as a user, a group, a game, an item, or an event, opens only its details in a dialog. A user, a group, or a game opens its preview through `getProfilePreviews().show`. Another thing opens its details dialog. A click on it never opens another page, never opens a browser, and never starts an action, such as Join or Buy.
- When the app has a page with more details about the thing, such as the profile of a user, a group, or a game, its dialog offers a button that opens that page.
- Never open a link in the system browser. Only the Discord and GitHub buttons in the title bar open the system browser. A Roblox page opens through Open in browser. Offer any other link, such as a social link or a link in a description, as a link to copy.
- Give every details dialog, every page of a profile, and every other page with a counterpart on the Roblox website a More actions menu with Open in browser, so that the user can do there what the app cannot. Its Copy section has the link, such as "Game link".
- Open in browser opens the Roblox page that matches what the app shows, such as the store of a group from its Items page. When Roblox has no matching page, it opens the closest one. Build the action with `openInBrowserAction`, which opens the page in the browser of the selected account, signed in. Keep every Roblox address in `lib/shared/roblox-pages.ts`.

### Lists

- Show every user, group, and game in a list with the same row: a picture, the name in `text-sm font-semibold`, a second line in `text-2xs`, badges, and a caret when the row opens something. `ProfileSummary` draws it.
- Give list rows the `list-row` building block, `h-12` with `size-9` thumbnails, and a 1px `border-line-subtle` separator. A row whose online status names a game or place is `h-16`, with three lines: name, username, and online status.
- Set `aria-selected="true"` or `data-selected` on the selected row, and `data-open` while its menu is open. `list-row` draws the hover and selection treatment.
- Make a list one tab stop. Give the selected row `tabindex="0"`, or the first row when no row is selected, and every other row `tabindex="-1"`. Mark the list container with `data-list` and its rows with `data-list-item`, and move between them with `ArrowUp`, `ArrowDown`, `Home`, and `End` through `moveListFocus`.
- When a list can be reordered, support dragging, `Ctrl+Shift+ArrowUp`, and `Ctrl+Shift+ArrowDown`. Announce the new position through a polite live region.
- When an account needs attention, its row replaces its online status with a line in the warning or danger tone, such as "Sign-in required" or a moderation status.
- Load a list that comes in pages as one growing list, never as pages to step through. End it with `LoadMore`, inside its scrolling container marked with `data-load-more-root`. Show the count of loaded items with "+" while more pages remain. When a later page fails, keep the items that are already loaded, and report the cause as an error notification.
- Distinguish an empty list, such as "No accounts yet", from a list with no matches, such as "No matching accounts". Tell the user how to change each state. Give the no-matches state a button that clears the filter and moves the focus to the search field or filter.
- In a grid of item tiles, make every tile in a row the same height. Keep the badges on a tile in one row, so that they never overlap, and let the lower-priority badge truncate.
- Build an item tile with `ItemTile.svelte`. The image well is the tile: the name and details sit below it, with no card around them. Place controls and badges on the well 4px from its edges.
- Show the empty, no-matches, and unavailable states of a sidebar list in the detail pane, not in the sidebar.
- Dock a bar that acts on a sidebar list, such as the selection toolbar, at the bottom of the list. Make it an `h-10` `bg-overlay` strip with a top border.
- When the user switches a tab or category that replaces the content of a scrolling region, scroll the region back to the top.
- Give each new setting a search entry in `lib/settings/settings-search.ts`, with its label, its description, and other words that people use for the same thing, and add the entry to its category. The account settings pages keep their search words next to each section.

### Menus

- Open a menu from its trigger on click. Open a context menu on right-click, `Shift+F10`, and the `ContextMenu` key.
- Move between menu items with the arrow keys, `Home`, and `End`. `Escape` closes the menu and returns focus to the trigger.
- Do not make right-click the only way to reach an important action. Also offer the action from a visible control, such as a More actions button.
- Build menus from `menu` and `menu-item`: 28px items across the full width, with `text-xs` medium text, a 16px icon on the left, and a check on the right for a chosen or toggled item. The options of a dropdown and the suggestions below a field are the same rows.
- Put destructive items last, after a `menu-separator`, with `text-danger`.

### Dialogs

- Build a dialog with `lib/shared/Dialog.svelte`, or from `dialog-card` inside `dialog-backdrop`, with `modalFocus` and the dialog transitions from `transitions.ts`. Set its width with a `max-w-*` container size.
- When a region inside the dialog scrolls, such as an item grid, set `hasFlexibleBody` and give the region `min-h-0`, so that the heading and the actions stay in view.
- Use `role="dialog"`, or `role="alertdialog"` for a confirmation.
- Put the title and an optional one-sentence description at the top, in `dialog-heading`.
- Put a `button-close` in the top-right corner. Omit it only when the user must complete the dialog, such as the vault lock screen.
- Put the actions at the bottom right, in `dialog-actions`: Cancel first, then the main action.
- While an action runs, disable the controls of the dialog and show the progress form of the label, such as "Removing…".
- Make `Escape` and the close button behave like Cancel. While an action runs, they do nothing.
- Report a failed action as an error notification, and keep the dialog open so that the user can try again.

### Destructive actions

- Confirm every destructive action in a dialog that names the affected item and the consequence. State when the action cannot be undone.
- Use `button-danger` only for actions that delete data or end something that cannot resume. Use the primary style for a reversible action, such as locking the vault.
- When an action can delete app data that has no backup, such as the vault, require the user to type a confirmation word, such as `RESET`. Actions on the data of other programs, such as cleaning or uninstalling Roblox, need only the confirmation dialog.

### Forms and validation

- Put a label above each field in `text-xs text-fg-muted`. Add "(optional)" to the label of an optional field.
- Validate a field after it loses focus or when the user submits the form. Do not show errors for a field that the user has not changed.
- Show a field error below the field in `text-danger-muted` only for a check that the frontend runs on the input, such as a price range or a date format. Set `aria-invalid="true"` on the field, and `field` draws a `border-danger/40` border. Report a failure that the backend returns as an error notification.
- Show the items of a requirement checklist in `text-fg-muted` until the user types. After that, mark each requirement as met or unmet with an icon and color.

### Loading, empty, and error states

- Never let loading move the layout. Content that arrives takes the place of a placeholder of the same size. For example, a 3D frame shows its playback bar disabled while the avatar loads.
- Show the first load of content as a skeleton shaped like that content: `skeleton-line` for text, `skeleton` blocks for images and controls, and `SkeletonList` rows as tall as the real rows. Show the parts that are already known, such as labels and headings, as real text.
- Keep each row of a facts list, details pane, or settings list in place from the first frame, and show a skeleton while its value loads. `MissingFactValue` shows the other cases for section-based data:
    - "N/A" in `text-fg-muted` when the value does not apply
    - "None" when the account has nothing of that kind
    - "Unavailable" in `text-fg-muted` when the value failed to load
    - "Unknown" when the value applies but is not known
    - "Not recorded" when a log or build has no record of it
    - "Not shared by Roblox" when Roblox hides it
- Give the loading region `role="status"` or `aria-busy="true"`, and give every skeleton a screen reader label, as `Skeleton` and `SkeletonList` do.
- Use the spinner for actions in progress: a pressed button, a refresh, a list that loads more rows below its rows, and a pane that waits for another region.
- When content refreshes, keep the existing content visible and replace the refresh icon with the spinner.
- Build an `empty-state` from a 28px icon, a title that says what is missing, one sentence that says how to fill it, and an action button when one exists.
- When content fails to load, never show its empty state. Show an `empty-state` with the regular `warning` icon, a title such as "Accounts unavailable", and a Try again button. Report the error as [Errors](#errors) describes. When earlier content is still shown, keep it.
- When a smaller region fails, such as the details of an outfit, show a short `text-fg-muted` label, such as "Outfit details unavailable", and a Try again button when one helps.

### Errors

Never show error text in the page: no error notices, error lines below content, or error messages in empty states and dialogs. Each failure shows an error notification or fails silently.

- Show an error notification when the user must know about the failure: a failed action, a failed load of a page, list, or dialog, a failed page of a list, and a failed search. Call `notifyErrors` with the notification title and a function that reads the error message, such as `notifyErrors("Badges not loaded", () => badges.error)`.
- Fail silently when the page already shows that the content is missing and the user loses nothing: a section whose facts show "Unavailable", secondary details in a dialog, a background refresh, and an image that does not load. The backend logs the failure.
- `notifyErrors` uses the message as the notification ID, so that one notification shows when two components report the same failure. Clear an error before the action runs again, so that a repeated failure shows again.
- Do not count down the wait of a rate limit.

### Tooltips

- Keep tooltip text short. On an icon-only control, make the tooltip match or expand the accessible name.
- Do not put information only in a tooltip, because screen readers do not read tooltip text. Put required information in the accessible name, a description, or visible text.
- Close the tooltip on `Escape`.

### Notifications

- Notifications appear as snackbars at the bottom center, above the status strip. When more than 3 are open, the older ones collapse behind a "Show N more" button.
- Give an error notification an action that helps the user recover when one exists. An error notification without an action stays for 8 seconds, and pauses while the pointer or focus is on it.

## Accessibility

- Give all text a contrast ratio of at least 4.5:1 against its background.
- Give meaningful icons, state indicators, focus rings, and the boundaries of checkboxes, radio buttons, and switches a contrast ratio of at least 3:1 against their background.
- Do not rely on color alone. Pair semantic color with text, an icon, or another cue.
- Use `--color-axis-x`, `--color-axis-y`, and `--color-axis-z` only to mark the X, Y, and Z axes. Give each value in an axis color its axis name for screen readers.
- Make every action available from the keyboard. Keep a visible focus indicator, and keep the focus order the same as the visual order.
- Give a switch input `role="switch"`.
- Give a resizer `role="slider"`, `tabindex="0"`, `aria-orientation`, `aria-valuenow`, `aria-valuemin`, and `aria-valuemax`, and resize it with the arrow keys. Do not use `role="separator"`, because the Svelte checker rejects a focusable separator.
- Announce notifications, including errors, through one polite live region. Use `role="alert"` only for a field error that blocks the form.
- Do not skip heading levels. The page or profile title is the `h1`, visually hidden when the tabs already name the page. Each tab panel or pane starts at `h2`, and its groups use `h3`. When the selected tab names a panel, give the panel a visually hidden `h2` with the tab label.
- Give each page one banner and one `main` landmark, labeled with the page name, that holds the sidebar, the content, and the resizer between them. The window title bar is the only top-level `header`. An account sub-page renders inside the `main` of Accounts, so it uses labeled `section` regions instead of another `main` or an `aside`.
- Give a container with an `aria-label` a role, such as `role="group"` on a list.

## Motion

Use quiet motion wherever it makes the interface feel responsive: something appears or disappears, a state changes, an action completes, or a control is hovered. When you build or change a component, check its entrance, state changes, and action feedback. Motion must feel immediate. If the user waits for an animation, it is too slow.

Use these durations and easings:

- Hover color: `duration-100`, `ease-in-out`
- Press feedback: `duration-75`, `ease-in-out`
- Tooltip: `duration-100`, `ease-out`
- Menu or popover enter: `duration-100`, `ease-out`
- Menu, popover, or dialog exit: `duration-75`, `ease-in-out`
- Dialog enter: `duration-150`, `ease-out`
- Small panel enter: `duration-150` maximum, `ease-out`
- Notification reflow: `duration-150`, `ease-in-out`

`ease-out` is the sharp entrance curve of the theme. `frontend/src/lib/shared/transitions.ts` defines the enter and exit transitions for surfaces that mount and unmount with `{#if}`, and reads the same durations from the `--duration-*` variables in `theme.css`. Reuse them.

### Motion patterns

These are examples, not a complete list.

- Surfaces: Animate a `popover` or `<dialog>` element with CSS: `starting:` for the entry state, `transition-discrete` for `display` and `overlay`, and `open:` for the open state. Use the `transitions.ts` transitions for a surface that mounts and unmounts with `{#if}`.
- Exits: Keep menus, dialogs, tooltips, notifications, and operation errors mounted during their exit transition. Reopening a closing surface reverses or cancels the exit and does not queue another animation. Restore focus only after a dialog finishes closing.
- Changed content: When the selected account, settings category, or filtered settings result changes, use `animate-enter` on the new content. Do not animate the outgoing content.
- Added items: Use `animate-enter` on an item added to a list, such as a browser or a tag.
- Indicators: Use `animate-pop` for an icon that appears in place or a status indicator that changes. Use `animate-bloom` for a check mark, a count badge, or a confirmation icon, such as Copied. Empty-state icons bloom in. Checkbox marks grow from `scale-50`.
- Selection: The selection bar of a `list-row` and the underline of a `tab` grow in with `scale`.
- Hover: Mark a refresh icon with `data-turn`, and a directional arrow or caret with `data-nudge="left"` or `data-nudge="right"`. Base styles turn the icon or nudge it 2px while the pointer is over its button.
- Disclosure: Rotate the caret 180 degrees with `transition-transform`, and use `animate-enter` on the revealed content.
- Press: An icon-only button may scale to `scale-95` while pressed.
- Progress: Grow a progress bar with `scale-x`, as `progress-bar` does.
- Notifications: Slide notifications to their new positions with `toastMove` from `transitions.ts` when another notification enters or leaves.
- Validation: Replay one horizontal nudge of at most 2px for 150ms with `replayValidationNudge`. Cancel the previous nudge before you replay it. Do not hide or delay the error text.

### Motion limits

- No transition exceeds 150ms. Entrances decelerate, and exits are faster than entrances.
- Animate only `transform`, `translate`, `rotate`, `scale`, and `opacity`, so that motion stays on the compositor. Hover and focus feedback may also transition `color`, `background-color`, and `border-color` with `transition-colors`.
- Do not animate layout properties, `filter`, `backdrop-filter`, blur, `box-shadow`, or color fills over large areas.
- Name the transitioned properties with `transition-colors`, `transition-opacity`, or `transition-transform`. Never use `transition` or `transition-all`.
- Move an element at most 2px. The `toastMove` slide is the only exception.
- Scale from 50% only small marks and badges, with `animate-bloom`. Scale larger surfaces from `scale-95` at most.
- Do not use bounce, spring overshoot, slow fades, decorative loops, staggered rows, `animate-ping`, `animate-pulse`, or `animate-bounce`.
- The only continuous animations are the functional loading indicators: the busy spinner, `animate-spin`, and the skeleton pulse, `animate-skeleton`. Do not run an idle `requestAnimationFrame` loop. Apply `will-change` only to an element that is about to animate.

### Reduced motion

The Animations setting in Settings > User Interface selects System, Reduced, or Full. System is the default and follows the `prefers-reduced-motion` preference of the OS.

`lib/shared/motion.ts` resolves the setting and sets `data-reduced-motion` on the root element. `base.css` defines the reduced-motion guard for that attribute and makes the `motion-safe` and `motion-reduce` variants follow it, and `transitions.ts` reads it through `reducedMotion()`. Define the guard only once, and do not query `prefers-reduced-motion` anywhere else.

Under reduced motion:

- Keep opacity and color transitions at their normal durations, so that state changes still fade instead of snapping.
- Remove all movement: transforms, scale, slides, hover nudges, and press feedback apply instantly or not at all.
- Stop the spinner and the skeleton pulse with `motion-reduce:animate-none`, but keep them visible as static loading indicators.
- Selected, expanded, loading, success, warning, and error states stay understandable without animation.

## Building blocks

_Editable list: keep its entries current without confirmation, as [AGENTS.md](../AGENTS.md#changing-the-documentation) describes._

Paths are relative to `frontend/src/`. Entries without a path are `@utility` classes in `components.css`. The logic helpers are in the [Shared helpers](./ARCHITECTURE.md#shared-helpers).

### Buttons

- `button-primary`: the one dominant action in a dialog, drawer, or empty state, such as the Launch button.
- `button`: a bordered secondary button with a text label.
- `button-ghost`: an icon-only button. `button-ghost-sm` is its 24px form. Add `bg-overlay` on an image.
- `button-icon`: an icon-only button with a border, for one that belongs to the field beside it.
- `name-link`: a name inside text that opens the preview of a user, a group, or a game, as `CreatorByline` shows it.
- `button-close`: the 24px close button of a dialog, notice, or error. It inherits the text color.
- `button-text`: a borderless text button for a secondary action below a field, such as Show password or Recovery options.
- `button-danger` and `button-warning`: confirmation actions with a danger or warning tone, as [Destructive actions](#destructive-actions) describes.
- Set `data-open` on a button while the menu that it opens is open.

### Inputs

- `field`: a text field. `search-field` wraps a search input with a leading icon and a clear button. Add `flex-none` to it in a column.
- `lib/shared/Select.svelte`: a dropdown. Use it instead of `<select>`. Pass its width with `className`. Set `variant="status-strip"` for its compact, borderless form in a status strip.
- `select-trigger`: the box that opens a list of choices, in `Select.svelte` and the animation picker.
- `lib/shared/NumberStepper.svelte`: a numeric input.
- `lib/shared/TimeField.svelte`: a time of day or a duration in hours, minutes, and optionally seconds, as one dropdown for each part. `lib/shared/DateField.svelte` is a date, as one dropdown each for the month, the day, and the year. Do not use a calendar or a text field for a time or a date.
- `range`: a slider. Set `--range-fill` to the filled share of the track, such as `40%`, because the track cannot read the value of its input. Set `--range-fill-start` where the fill begins when it grows from a value inside the range, such as `50%`.
- `checkbox`: a checkbox. `check-option` is a checkbox with a label and an optional description. Render the check mark with `lib/shared/CheckboxMark.svelte`, and set `isIndeterminate` for a partial selection.
- `switch`: a switch. Its input has `role="switch"`.
- `radio` inside `radio-option`: a radio button with its label.
- `action-strip` with `lib/shared/RobloxActionStrip.svelte`: every action that changes Roblox for the selected account, as icon-only buttons with a tooltip that names the action. A divider ends the strip, and the actions that change only the app follow it. Set `aria-pressed` on a toggled action and `data-tone` on a destructive or warning one. Set `aria-disabled` instead of `disabled` on an action that Roblox refuses, and name the reason in its label, so that the keyboard reaches the reason.
- `segmented`: two to four mutually exclusive options that stay visible, as buttons with `aria-pressed` or as labels around radio inputs.
- `checklist`: requirements that turn valid or invalid as the user types, with `data-touched` and `data-valid`.

### Surfaces and feedback

- `popover`: the surface of everything that floats over a page beside its trigger, such as the list of a `Select` or the Filters panel. `menu` uses it.
- `menu`, `menu-item`, `menu-item-danger`, `menu-item-warning`, `menu-heading`, and `menu-separator`: menus and context menus. `menu-item` is also an option of a dropdown or a suggestion, and `menu-heading` also heads a group in a sidebar navigation list. `submenu` opens beside a menu item on hover or focus.
- `lib/shared/Dialog.svelte`, with `dialog-backdrop`, `dialog-card`, `dialog-heading`, `dialog-field`, and `dialog-actions`: dialogs, as [Dialogs](#dialogs) describes.
- `lib/shared/ConfirmationDialog.svelte`: every confirmation that needs only a title, a description, and one action, and optionally the account that acts on Roblox and a list of the changes.
- `notice-warning` and `notice-note`: inline notices. Never show an error in a notice.
- `lib/notifications/notification-center.svelte.ts`: notifications.
- `lib/notifications/error-notifications.svelte.ts`: `notifyErrors`, which shows each error message of a component as an error notification.
- `lib/shared/Tooltip.svelte`: tooltips, through the `data-tooltip` attribute.
- `transfer`: the progress of a download or an installation. `progress-bar`: a square bar for any share, such as the progress of a download or the players in a server.
- `spinner`: the busy spinner on an icon. `lib/shared/RefreshIcon.svelte` shows the refresh icon, or the spinner while `isRefreshing` is true.
- `skeleton` and `skeleton-line`: placeholders for content that is loading. `skeleton` is a pulsing block that takes its size and radius from utilities. `skeleton-line` is as tall as a line of the surrounding text.
- `lib/shared/Skeleton.svelte`: one `skeleton-line` with a screen reader label. Pass its width with `className`.
- `lib/shared/SkeletonList.svelte`: placeholder rows for a list, in a `role="status"` region. `lib/shared/SkeletonMediaRow.svelte` is a row with an image and two lines, and `lib/shared/SettingsRowsSkeleton.svelte` is a set of `settings-row` placeholders.
- `lib/shared/SkeletonTile.svelte`: a placeholder item tile in a grid. Set `hasDetailLine={false}` when the real tiles show only a name.
- `lib/shared/LoadMore.svelte`: the end of a list that loads in pages. It loads the next page when the end of the list comes within 160px of view, and always shows a "Load more" button in case the automatic load does not run. After a failed page, it stops until the user presses the button.
- `lib/shared/SearchResultsBar.svelte`: the bar docked below a list of search results, with the count of loaded results and Clear search.
- `lib/shared/MissingFactValue.svelte`: the value of a fact whose section has no value yet, as [Loading, empty, and error states](#loading-empty-and-error-states) describes.

### Content

- `empty-state`: empty, loading, and unavailable states for a page or pane.
- `section-heading`: the heading of a section inside a page, pane, or dialog, as text with an optional `heading-count` and action, without an icon. `settings-section` uses it for its `h3`.
- `heading-count`: the count beside a section heading or a sidebar title.
- `count-line`: how much a list shows, as a sentence, such as "0 of 26 owned". A bare number beside a heading uses `heading-count`.
- `metadata-line`: the technical line under the title of a profile, preview, or details dialog, such as the username and the IDs.
- `lib/shared/ProfileStats.svelte`: the headline numbers of a profile, as one line of numbers with their labels.
- `lib/shared/ProfileToolbar.svelte`: the top row of a profile and of each of its pages, with `lib/shared/ProfileTabs.svelte` on the left, the actions on the right, and More actions at the end. `lib/shared/ProfilePageHeader.svelte` is the toolbar with the title of the page for screen readers.
- `lib/shared/ProfileHeader.svelte`: the picture, the name, and the lines below the name at the top of the Overview of an account, a user, a group, or a game.
- `lib/shared/CreatorByline.svelte`: the creator or owner of a game, an item, or a group, in one line with a link to their preview.
- `lib/shared/MoreActionsMenu.svelte`: the More actions button at the top right of a details dialog or a page, with its menu. A profile opens its own menu from `ProfileToolbar`.
- `lib/shared/LinkButton.svelte`: a link that a page shows, such as a social link. It opens a Roblox page through Open in browser, and copies any other link.
- `lib/shared/ProfileSummary.svelte`: the content of every row that shows a user, a group, or a game: its image, its name, a line below the name, and badges. Set `isCompact` in a list inside a dialog or another row.
- `lib/shared/ProfileRow.svelte`: a `ProfileSummary` outside a selectable list. With an action, the whole row is a button that ends in a caret. List the rows in `profile-rows`, where each row starts with a line. `lib/shared/CreatorRow.svelte` shows a user or a group by ID, `lib/games/GameRow.svelte` shows a place by ID, and `lib/shared/ProfileRowSkeleton.svelte` stands in for a row while it loads.
- `link-row`: a row outside a selectable list that opens something. Its hover fill reaches 8px past both ends, so that the row lines up with its heading.
- `dialog-list`: the frame of a list in a dialog that scrolls or that the user selects from.
- `lib/shared/SavedAccountRelations.svelte`: the Saved accounts section of a user, a game, or an item, with badges that name how each other saved account relates to it.
- `lib/shared/AccountConfirmationActions.svelte`: the bottom row of a confirmation that changes Roblox or spends Robux, with the saved account that acts on the left and the actions on the right.
- `lib/shared/SettingChangeList.svelte`: the list of changed settings, each with its value before and after, that a confirmation shows before it saves.
- `thumbnail`: the frame of every image that is not an item tile, such as an avatar, a group icon, or the 3D view of an item. Add its size. Add `bg-canvas` for a large one.
- `badge`: a 20px label that states a short fact about the thing beside it, such as Premium or Edited. Set `data-tone` for a success, warning, or danger fact, and add `bg-overlay` on an image. `lib/shared/LabeledBadges.svelte` shows a set of badges with icons and tooltips.
- `count-badge`: the count on a tab, a row, or a button, such as unread chats. Add `bg-accent-strong` for a count of active filters.
- `chip`: a choice that the user can remove, such as an active filter or a selected friend, with its remove button at the end.
- `lib/shared/ItemTile.svelte`, with `tile`, `tile-image`, and `tile-zoom`: item tiles in a grid. The button carries `group/tile` and `tile`, its image well `tile-image`, and the image inside the well `tile-zoom`. Set `isWide` for a 16:9 image, such as the image of an event.
- `list-row`: a row in a selectable list, with `data-selected` and `data-open`. Show a drop position while dragging with `shadow-drop-before` or `shadow-drop-after`.
- `list-toolbar`: the row of filters and counts above a list or grid in a pane.
- `facts`: a list of labels and values, written as a `<dl>`. Below a `section-heading`, it starts with a line, as a `settings-section` does. Set `data-tone` on a row for a success, warning, danger, or muted value.
- `detail-grid`: compact label and value pairs in columns.
- `timeline`: a two-column timeline of markers and events.
- `server-table`, `server-columns`, and `server-row`: the game server tables.
- `lib/games/ServerTile.svelte`, with `server-tiles`, `server-tile`, `server-stats`, and `server-health`: the Roblox, RoValra, and friends' server lists, one block per server, split by hairlines, with its location, status badges, friends, headline numbers, and expandable details. Set `data-density="compact"` on `server-stats` for the details, `data-tone` on a cell for a warning or danger value, and `data-font="sans"` on a value that is interface text.
- `lib/games/ServerFriend.svelte`: a friend in a server, as a compact `ProfileRow` that opens their preview.
- `text-block`: a longer text. Code and raw values sit on a `bg-fill` block. With `data-variant="prose"`, a description or another text that people write has no fill and no border.
- `lib/shared/Timestamp.svelte`, `lib/shared/CompactNumber.svelte`, and `lib/shared/SensitiveValue.svelte`: formatted dates, compact numbers, and hidden secrets.
- `lib/model-viewer/ModelFrame.svelte`: the one 3D viewer, with its toolbar for coordinates, reset view, and camera and lighting. Show every 3D model through it.
- `lib/model-viewer/AnimationControls.svelte`: the playback bar of a 3D avatar, with play and pause, the animation, the speed, and a seek bar.
- `frame-readout-top-left` and `frame-readout-bottom-left`: small technical readouts docked into a corner of a frame, such as camera coordinates.

### Layout

- `tab`: a tab of any level, with `aria-current="page"` on the selected page tab, or `aria-selected` on the selected tab of a pane, such as a section of the avatar editor.
- `tab-bar`: the 36px row that holds a row of `tab` elements.
- The workbench: the sidebar and detail pane layout of Accounts, Social, Groups, Games, Marketplace, and Logs Explorer, with `lib/layout/SidebarResizer.svelte` as the resizer and `lib/layout/StatusBar.svelte` as the status strip of Accounts.
- `lib/shared/ResizeHandle.svelte`: the 1px line between two regions that resizes the region on its left. `SidebarResizer.svelte` places it beside a sidebar, and the instance explorer places it between two columns.
- `status-strip`: the `h-6` strip at the bottom of a workbench page.
- `lib/layout/AccountSwitcher.svelte`: the account switcher at the left of the status strip of Social, Groups, Games, Marketplace, and Logs Explorer.
- `settings-page`, `settings-header`, `settings-layout`, `settings-sidebar`, `settings-nav` with `nav-item`, and `settings-content`: Settings, account settings, chats, and other sub-pages with a navigation sidebar.
- `settings-section`, `settings-rows`, `settings-row`, and `settings-row-copy`: groups of settings. A `settings-section` starts with a line, and its `h3` shows above the line. Put a setting that refines the setting before it, such as an update interval under its switch, in `settings-suboptions`.
- `lib/shared/SettingRow.svelte`: one setting in `settings-rows`, as a switch, a list of options, or a control that the page passes, such as a `TimeField` with a Save button. It shows the saved value until the change saves.
- `lib/shared/NoMatchingSettings.svelte`: the no-matches state of a settings search, with a Clear search button.
- `scrollbar-stable`: reserves the scrollbar gutter in a scrolling region, so that its content keeps its width on every page.

## Design checklist

Review the full screen, then each component in each state, in a 1080px by 600px window at 100% scaling and then in a 2× screenshot.

- [ ] The UI is usable without instructions, and each screen reads as one system that matches its neighbors in anatomy, alignment axes, and spacing rhythm.
- [ ] All values come from tokens or stock scales, and the change reuses building blocks. A new pattern has a name and a reason.
- [ ] Each radius matches its role. Borders are 1px, or 2px for indicators.
- [ ] Control, row, and thumbnail sizes match across adjacent components. Related items are closer than unrelated items, and sibling surfaces use the same padding.
- [ ] Edges share axes across components, with no 1px or 2px near-misses. Adjacent text shares a baseline. Icons look centered.
- [ ] The layout holds at the minimum window size, truncates in priority order, and does not shift on load.
- [ ] Size, weight, and color of text match the role, and the hierarchy reads in a squint test.
- [ ] Surfaces follow the elevation order, contrast meets [Accessibility](#accessibility), and semantic color shows only meaning.
- [ ] Each applicable state exists and matches across components: hover, pressed, focus-visible, selected, disabled, loading, empty, success, and error. Focus rings are not clipped.
- [ ] Every action works from the keyboard, with visible focus, labels, and accessible tooltips.
- [ ] Each element has a function. No decoration, redundant labels, or repeated values, and at most one dominant action per surface.
- [ ] Every destructive action asks for confirmation.
- [ ] Errors and results reach the user as notifications that are timely, actionable, and deduplicated.
- [ ] Feedback is immediate, duration and easing match the role, surfaces enter from their trigger, and states stay clear under reduced motion.
