Build Request 1 of 3 of the SproutDo spec below: Who uses it, Pages, Look, Not wanted, Epic 1 and Epic 3. Today's Garden leaves out the tree card and the Care Shop (items 2 and 5); a later request adds them, and nothing is shown in their place. Ignore coins shown by the tree/shop until then, but keep the coin balance and the daily reward of US-1.3.

# Product Requirements & User Stories: SproutDo (v2.2)

**Document Version:** 2.2 (v2.1 plus the points the second build had to guess; see the end)

**Application:** SproutDo — Daily To-Do List & Virtual Tree Care Sanctuary

**Language:** English


## Overview

SproutDo combines daily habit tracking with a virtual tree-growing game. Users complete daily recurring tasks and custom one-off tasks to earn **10 coins per day**, which are spent on caring for a virtual tree. The tree thrives as long as it receives care at least once within every 15-day rolling window, evolving across **5 visual growth stages** up to **350 Care Points**, but dies if it goes 15 days without care.

## Who uses it

* One person at a time, in their own browser. There is no sign-in and no account.
* All data (tasks, coins, Care Points, the tree, the last care date) is kept in that browser's local storage and survives closing and reopening the browser.
* A "day" is a calendar day in the device's local time. It starts at 00:00.
* If Today's Garden is open at 00:00, it switches to the new day by itself within 1 minute, with no reload: the list, the progress line and the `All done` badge reset as in US-1.1. The same happens when a page is opened, reloaded or brought back to the front after 00:00.
* A first visit starts with 0 coins, a Stage 1 Seed planted today, and these 3 default tasks: `Drink water`, `Read 10 pages`, `Walk 15 minutes`.
* If the app finds no tree saved (a browser that used SproutDo before the tree existed), it plants a Stage 1 Seed with 0 Care Points that day.

## Pages

There are 3 pages. Every page shares the same frame.

**Shared frame (every page)**

* Header: the SproutDo logo (links to Today's Garden), then the links `Today's Garden` and `Settings`. The current page's link is highlighted.
* On a phone (narrower than 640 px) the two links move into a menu opened by a button labelled `Menu`.
* Footer: `© 2026 SproutDo` on the left, `Finish your daily tasks and grow a tree.` on the right.
* Browser tab titles: `Today's Garden · SproutDo`, `Settings · SproutDo`, `Page not found · SproutDo`.

**Today's Garden** (`/`), top to bottom:

1. Heading `Today's Garden`.
2. Tree card: the tree picture for its stage (a simple flat drawing, one per stage, and a bare tree when Dead; no photos), the stage name (`Stage 2 · Sprout`), a progress bar with `45 / 70 pts` (or `Max Stage`), and the health line (see US-2.3).
3. Coin balance: `12 coins`, with a coin icon. Never a bare number.
4. Daily progress: `3 of 5 tasks completed · 60%` and a progress bar. With no tasks: `No tasks for today yet`.
5. Care Shop: heading `Care Shop`, three cards in a row (stacked on a phone). Each card shows the item name, its cost and its points (`10 coins · +10 pts`) and a button `Buy Water` / `Buy Fertilizer` / `Buy Sunshine`.
6. Task list: each task has a checkbox, its text and a badge `Daily` or `Today`. A `Today` task also has a `Delete` button. Daily tasks come first, in their Settings order, then Today tasks in the order they were added.
7. Add task: a text field with the placeholder `Add a task for today` and a button `Add task`.

**Settings** (`/settings`), top to bottom:

1. Heading `Settings`, then a link `Back to Today's Garden`.
2. A text field with the placeholder `New default task` and a button `Add`.
3. The list of default tasks. Each row shows the text and buttons `Edit` and `Delete`. While editing, the row shows a text field and buttons `Save` and `Cancel`.
4. With no default tasks: `No default tasks yet. Add one above.`

**Page not found** (any other address):

* Heading `Page not found`, the text `Nothing grows at this address.` and a link `Back to Today's Garden`.

## Look

* Style: calm and garden-like, soft rounded corners of 12 px.
* Light theme: background cream `#F7F5EC`, text deep green `#1F3A2B`, accent leaf green `#2F6B3A` (buttons, with white labels), coin yellow `#F2B632` for the coin icon only (never as a text color on cream).
* Dark theme follows the device: background `#13201A`, text `#E8F0E9`, accent `#7FC68A` (buttons, with `#13201A` labels).
* Fonts: Roboto for text, Instrument Serif for headings, Geist Mono for numbers. Base text size 16 px.
* Every text, button label and link has a contrast of at least 4.5:1 with its background in both themes, including disabled buttons.
* Every control shows a visible outline when it has keyboard focus.
* Every page fits a 375 px wide phone with no sideways scrolling.

## Not wanted

Sign-in or accounts, syncing between devices, keeping two open tabs in step (the last change saved wins; the other tab shows it after a reload), more than one tree, sharing or leaderboards, reminders or notifications, buying coins with real money, recurring custom tasks, and a search box.

## Epic 1: Daily Task Management & Coin Rewards

### US-1.1: View and Complete Daily Tasks

* **User Story:** As a user, I want to see my daily default tasks alongside any custom tasks I add for today, so I can track everything I need to accomplish in a single day.

* **Acceptance Criteria:**

  * When a new calendar day begins, every default task appears in today's list, unchecked.
  * Custom tasks from earlier days are not in today's list.
  * The user can check and uncheck any task. A checked task's text is struck through. Unchecking a task of a complete list removes the `All done` badge; coins already earned today stay.
  * The progress line updates at once: with 5 tasks and 3 checked it reads `3 of 5 tasks completed · 60%`. Percentages are rounded down to whole numbers.

### US-1.2: Add Custom Daily Tasks

* **User Story:** As a user, I want to create temporary tasks specific to today, so I can track one-off responsibilities without adding them to my permanent routine.

* **Acceptance Criteria:**

  * Typing a task and pressing `Add task` or Enter adds it to today's list, unchecked, with a `Today` badge. Default tasks show a `Daily` badge.
  * Leading and trailing spaces are removed. An empty task is not added, and the field shows `Type a task first`.
  * A task can be at most 80 characters. The field stops accepting text at 80 characters.
  * Two tasks may have the same text.
  * Any language and emoji are allowed (`Đọc sách 📚`), and an 80-character limit counts each emoji as one character.
  * Pressing `Add task` twice quickly adds the task once.
  * `Delete` removes a custom task from today's list. Default tasks cannot be deleted here, only in Settings.
  * Adding a task after the list was complete removes the `All done` badge until every task is checked again. Coins already earned today stay.

### US-1.3: Earn Coins Upon Completing All Tasks

* **User Story:** As a user, I want to earn 10 coins when I finish every task on my daily list, so I am rewarded for completing my entire day's plan.

* **Acceptance Criteria:**

  * The list must hold at least 1 task to earn the reward. An empty list earns nothing.
  * When the last unchecked task is checked, 10 coins are added and a message `+10 coins — all tasks done today!` appears for 4 seconds. The progress line shows an `All done` badge.
  * Deleting the last unchecked task counts as completing the list: if at least 1 task is left and all are checked, the 10 coins are added (once per day).
  * The reward is earned at most once per calendar day: unchecking and checking again, adding and deleting tasks, does not add more coins.
## Epic 3: Settings & Default Task Configuration

### US-3.1: Manage Default Tasks in Settings

* **User Story:** As a user, I want a Settings page to view, add, edit, and remove my default tasks, so I can customize my recurring daily routine over time.

* **Acceptance Criteria:**

  * The user can move between Today's Garden and Settings with the header links, the `Back to Today's Garden` link and the browser back button; nothing is lost.
  * Settings lists all default tasks in the order they were added.
  * `Add` adds a default task (same rules as US-1.2: trimmed, not empty, at most 80 characters). It also appears in today's list at once, unchecked. If today's list was complete, the `All done` badge goes until every task is checked again; coins already earned today stay.
  * `Edit` turns the row into a text field holding the task's text, with `Save` and `Cancel`. One row is edited at a time: `Edit` on another row cancels the first.
  * `Save` (or Enter) uses the rules of US-1.2: the text is trimmed, the field stops at 80 characters, and an empty text keeps the row in editing, shows `Type a task first` and keeps the old text. A saved text changes in Settings and in today's list, and the task keeps its checked state.
  * `Cancel` (or Escape) keeps the old text.
  * `Delete` removes a default task from Settings and from today's list. Coins already earned today stay. If at least 1 task is left and all are checked, the day's reward is earned as in US-1.3 (once per day).
  * Every change is saved in the browser at once and is still there after a reload.
