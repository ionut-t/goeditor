# Changelog

## [0.27.1](https://github.com/ionut-t/goeditor/compare/v0.27.0...v0.27.1) (2027-01-02)


### Bug Fixes

* **layout:** handle cursor positioning inside multi-rune graphemes ([#193](https://github.com/ionut-t/goeditor/issues/193)) ([d22f96d](https://github.com/ionut-t/goeditor/commit/d22f96dbb95dea70b80557fcc5d4403c227730df))
* **render:** layer selection style over text styles ([#190](https://github.com/ionut-t/goeditor/issues/190)) ([bb6755b](https://github.com/ionut-t/goeditor/commit/bb6755be6d47f0c43324da43586ad32ab2b28df2))
* **render:** show search over highlighted words ([#192](https://github.com/ionut-t/goeditor/issues/192)) ([9c94698](https://github.com/ionut-t/goeditor/commit/9c9469827d444c70ad4df32b4b49fbab8d023159))

## [0.27.0](https://github.com/ionut-t/goeditor/compare/v0.26.1...v0.27.0) (2026-12-29)


### ⚠ BREAKING CHANGES

* **core:** State.YankSelection is replaced by State.YankHighlight (read its Type, Start, and End fields); Editor.Copy is removed (send yy or visual-mode y through HandleKey instead).

### Features

* **core:** add a register store with Vim's register rules ([#178](https://github.com/ionut-t/goeditor/issues/178)) ([33fe480](https://github.com/ionut-t/goeditor/commit/33fe480e948e7eccc0edb49aaf8919ec4a2038cc))


### Bug Fixes

* **core:** keep the visual anchor inside the text ([#183](https://github.com/ionut-t/goeditor/issues/183)) ([8298f4f](https://github.com/ionut-t/goeditor/commit/8298f4ffbec070fd996bd9383176b7887599bb36))


### Code Refactoring

* **core:** give yanks explicit ranges ([c0f6721](https://github.com/ionut-t/goeditor/commit/c0f6721b298a8c9df02ebec29bd16c5419332726))

## [0.26.1](https://github.com/ionut-t/goeditor/compare/v0.26.0...v0.26.1) (2026-12-03)


### Bug Fixes

* **render:** optimise buffer line retrieval for large files ([#169](https://github.com/ionut-t/goeditor/issues/169)) ([006fe0b](https://github.com/ionut-t/goeditor/commit/006fe0b92d849c8f5a17747cf4d5cb0c424eb7d9))

## [0.26.0](https://github.com/ionut-t/goeditor/compare/v0.25.0...v0.26.0) (2026-11-27)


### ⚠ BREAKING CHANGES

* **editor:** Editor.Save now relies on an externally provided WriteFunc via SetWriteFunc; writes are now asynchronous and require completion signaling.

### Bug Fixes

* **editor:** count the buffer as saved only after the host's write succeeds ([41a6cf7](https://github.com/ionut-t/goeditor/commit/41a6cf7065d7a039c2c509ed1594e2b654ee23c8))
* **highlighter:** consolidate token caching and improve markdown sync ([#165](https://github.com/ionut-t/goeditor/issues/165)) ([36bd298](https://github.com/ionut-t/goeditor/commit/36bd29848127f6bd4c97c359637bbf56a532a99c))
* **highlighter:** keep markdown code blocks coloured and stop re-lexing on every key ([#161](https://github.com/ionut-t/goeditor/issues/161)) ([368395e](https://github.com/ionut-t/goeditor/commit/368395e8b7b9fbac57b1e469614c1687ca549e5f))


### Performance Improvements

* **editor:** optimise highlighted word matching logic ([#163](https://github.com/ionut-t/goeditor/issues/163)) ([ca49453](https://github.com/ionut-t/goeditor/commit/ca49453d5395bdf4c750d3248e6c969b0c9c42de))

## [0.25.0](https://github.com/ionut-t/goeditor/compare/v0.24.0...v0.25.0) (2026-11-25)


### ⚠ BREAKING CHANGES

* **core:** Editor interface now requires CommandPending() bool method implementation.

### Features

* **core:** add CommandPending to track incomplete commands ([fc5f2cd](https://github.com/ionut-t/goeditor/commit/fc5f2cd50b4b3232d49adf2bffcc2ef5c9b0b101))

## [0.24.0](https://github.com/ionut-t/goeditor/compare/v0.23.0...v0.24.0) (2026-11-24)


### ⚠ BREAKING CHANGES

* **editor:** The Buffer interface now requires an appendSaved(text []rune, replaceEmpty bool) method to support streaming appends.

### Features

* **editor:** add AppendBytes and FlushAppend for streaming output ([26d6599](https://github.com/ionut-t/goeditor/commit/26d65990a99cb839bfd5d5c888850928aed5a0a5))

## [0.23.0](https://github.com/ionut-t/goeditor/compare/v0.22.0...v0.23.0) (2026-11-15)


### ⚠ BREAKING CHANGES

* **cmdline:** The internal constructor newSearchMode now requires an additional *histories parameter.

### Features

* **cmdline:** add command and search history ([8463986](https://github.com/ionut-t/goeditor/commit/846398645a55776511f5ebc3872fafc687e06617))


### Bug Fixes

* **editor:** keep one signal listener outstanding ([#141](https://github.com/ionut-t/goeditor/issues/141)) ([5476147](https://github.com/ionut-t/goeditor/commit/5476147244277517e416403adfd8afac5e00cf72))

## [0.22.0](https://github.com/ionut-t/goeditor/compare/v0.21.0...v0.22.0) (2026-11-13)


### ⚠ BREAKING CHANGES

* **editor:** WithSearchInputCursorMode is removed; the search line has a steady cursor like the command line.

### Features

* **editor:** edit the command line with a cursor and Vim keys ([#151](https://github.com/ionut-t/goeditor/issues/151)) ([f9fc999](https://github.com/ionut-t/goeditor/commit/f9fc999c47a2c4649a2a0b57c667b9188cd9ec74))


### Bug Fixes

* **editor:** edit search on the core command line ([0fed793](https://github.com/ionut-t/goeditor/commit/0fed793131d06998debe8efcbb03d5489526510b))
* **editor:** handle multibyte and multi-rune key input ([#152](https://github.com/ionut-t/goeditor/issues/152)) ([6292fb5](https://github.com/ionut-t/goeditor/commit/6292fb5ff320cde915fe14b62dbc072a220f351f))
* **search:** support empty patterns and align word search with Vim ([#154](https://github.com/ionut-t/goeditor/issues/154)) ([01b5988](https://github.com/ionut-t/goeditor/commit/01b5988eb0a1fc43dce90f15ad5d3c1fd8e35051))
* **ui:** ensure search bar background spans full width ([#149](https://github.com/ionut-t/goeditor/issues/149)) ([66dbb7f](https://github.com/ionut-t/goeditor/commit/66dbb7f8e98dc5beb090bd9bdc0e036f1b16468c))

## [0.21.0](https://github.com/ionut-t/goeditor/compare/v0.20.0...v0.21.0) (2026-11-12)


### ⚠ BREAKING CHANGES

* **editor:** `New` no longer queries the terminal for its background colour and always uses the dark default theme unless `WithDarkBackground` is passed; apps in light terminals should pass `WithDarkBackground(false)` or call `WithTheme(DefaultTheme(msg.IsDark()))` on `tea.BackgroundColorMsg`.

### Bug Fixes

* **editor:** remove blocking terminal background query ([b292e62](https://github.com/ionut-t/goeditor/commit/b292e6293ed80f953e10836efc950f7f546384a9))

## [0.20.0](https://github.com/ionut-t/goeditor/compare/v0.19.0...v0.20.0) (2026-11-10)


### Features

* **editor:** add IsCompletionMenuVisible ([#143](https://github.com/ionut-t/goeditor/issues/143)) ([4dabee0](https://github.com/ionut-t/goeditor/commit/4dabee0f390cf1835349415ed709bee80914e961))
* **editor:** add WithDarkBackground option ([#142](https://github.com/ionut-t/goeditor/issues/142)) ([9d60f16](https://github.com/ionut-t/goeditor/commit/9d60f16ffd764fb4ce741906e3a082c947393c66))

## [0.19.0](https://github.com/ionut-t/goeditor/compare/v0.18.0...v0.19.0) (2026-11-06)


### Features

* **textobject:** add count support for bracket and quote text objects ([#134](https://github.com/ionut-t/goeditor/issues/134)) ([b2832a5](https://github.com/ionut-t/goeditor/commit/b2832a5bab9e75f9c4a6b231dd5db6a89a9e1e6b))
* **textobject:** follow Vim for quote objects on a selection ([#137](https://github.com/ionut-t/goeditor/issues/137)) ([fdb2558](https://github.com/ionut-t/goeditor/commit/fdb2558f591c71b285d01a872c3bf6111ae86776))
* **visual:** add gu, gU and g~ on a selection ([#139](https://github.com/ionut-t/goeditor/issues/139)) ([ae9a1ae](https://github.com/ionut-t/goeditor/commit/ae9a1aef29f5b5f9d9d8a1cea177cdd400c19111))


### Bug Fixes

* **search:** drop the search highlight once an edit changes the match ([#138](https://github.com/ionut-t/goeditor/issues/138)) ([73d37c2](https://github.com/ionut-t/goeditor/commit/73d37c2638cba546b8005ac87fe9ee6772ccacda))
* **textobject:** implement Vim's 'current_quote' behaviour for quote pairs ([#136](https://github.com/ionut-t/goeditor/issues/136)) ([7afe1c8](https://github.com/ionut-t/goeditor/commit/7afe1c8d7ecd81a595ed756f7d15e8540ee71431))

## [0.18.0](https://github.com/ionut-t/goeditor/compare/v0.17.0...v0.18.0) (2026-11-04)


### Features

* **core:** implement r&lt;Enter&gt; to replace characters with a line break ([#132](https://github.com/ionut-t/goeditor/issues/132)) ([35a01f3](https://github.com/ionut-t/goeditor/commit/35a01f383f698cb5d10c77dde12206e3fbd1ec71))
* **textobject:** implement Vim-like block object behaviour on selections ([#133](https://github.com/ionut-t/goeditor/issues/133)) ([805e7cb](https://github.com/ionut-t/goeditor/commit/805e7cb5d91cc901ffbf69a9249ede5b016dd3da))
* **visual:** implement join and replace operators ([#130](https://github.com/ionut-t/goeditor/issues/130)) ([5d1f13f](https://github.com/ionut-t/goeditor/commit/5d1f13fbfa346b148af2940fcc13e0a7bc76fc37))

## [0.17.0](https://github.com/ionut-t/goeditor/compare/v0.16.0...v0.17.0) (2026-11-03)


### Features

* **core:** allow case-change h/l motions to wrap across lines ([#125](https://github.com/ionut-t/goeditor/issues/125)) ([7948bf0](https://github.com/ionut-t/goeditor/commit/7948bf0b825111d8d5a10bf9e460c6a0dca000ca))
* **visual:** implement counted paste and line selection ([#128](https://github.com/ionut-t/goeditor/issues/128)) ([fe13503](https://github.com/ionut-t/goeditor/commit/fe135030ea47e0edd2e2ac0571839f93bd433450))
* **visual:** implement text objects in visual line mode ([#129](https://github.com/ionut-t/goeditor/issues/129)) ([9531e5b](https://github.com/ionut-t/goeditor/commit/9531e5b77238e1e96e52ecff179a34a4dfcebe75))

## [0.16.0](https://github.com/ionut-t/goeditor/compare/v0.15.1...v0.16.0) (2026-11-02)


### Features

* **core:** add h, l, j, k, f, F, t, T, ; and , to gU, gu and g~ ([#120](https://github.com/ionut-t/goeditor/issues/120)) ([afefac0](https://github.com/ionut-t/goeditor/commit/afefac0fe6d790cf42a923581e03482772f1d187))


### Bug Fixes

* **case:** align linewise operator behaviour with Vim ([#122](https://github.com/ionut-t/goeditor/issues/122)) ([b1d2bef](https://github.com/ionut-t/goeditor/commit/b1d2bef469bf8327119a5322731d9e2a84736952))
* **core:** cross lines with dh, dl and X when MoveAcrossLines is on ([#123](https://github.com/ionut-t/goeditor/issues/123)) ([6bae5f8](https://github.com/ionut-t/goeditor/commit/6bae5f8346e2d2130fcfeac2a75aa0c5613ca6ed))

## [0.15.1](https://github.com/ionut-t/goeditor/compare/v0.15.0...v0.15.1) (2026-10-31)


### Bug Fixes

* **core:** move the cursor for gU, gu and g~ on an empty block ([#118](https://github.com/ionut-t/goeditor/issues/118)) ([0964c90](https://github.com/ionut-t/goeditor/commit/0964c90972fa4602b949e24b76926c6abb14a145))
* **core:** read a digit after visual i/a as the object, not a count ([#119](https://github.com/ionut-t/goeditor/issues/119)) ([69426f1](https://github.com/ionut-t/goeditor/commit/69426f19a6cf542e16c49faf79c2765fb13f1552))
* **motion:** let f, t, ; and , set j/k's column ([#116](https://github.com/ionut-t/goeditor/issues/116)) ([98559d5](https://github.com/ionut-t/goeditor/commit/98559d563fa14ce2ff0e2a7250a718bf3b5848ff))

## [0.15.0](https://github.com/ionut-t/goeditor/compare/v0.14.2...v0.15.0) (2026-10-30)


### ⚠ BREAKING CHANGES

* **motion:** core.SearchOptions.IsWordChar is replaced by CharClass (func(rune) int; nil uses the editor's classes), the Cursor word motions (MoveWordForward, MoveWordToEnd, MoveWordBackward, MoveWordToEndBackward) take a func(rune) int class function instead of func(rune) bool, and core.Editor has a new CharClass method.

### Bug Fixes

* **core:** keep or set j/k's column where Vim does ([#113](https://github.com/ionut-t/goeditor/issues/113)) ([a4a75a5](https://github.com/ionut-t/goeditor/commit/a4a75a5e870fa3194d5c1c610be5336de936c348))
* **core:** let Esc cancel a pending visual command, not the mode ([#115](https://github.com/ionut-t/goeditor/issues/115)) ([4b1383b](https://github.com/ionut-t/goeditor/commit/4b1383bc50a7ff422132ca0aa6fe44bca31be38b))
* **core:** take the white space around a" ([#114](https://github.com/ionut-t/goeditor/issues/114)) ([e5b4b5a](https://github.com/ionut-t/goeditor/commit/e5b4b5a0d5801f4bc5953647c1cdb595afff69be))
* **motion:** split words by Vim's character classes ([#110](https://github.com/ionut-t/goeditor/issues/110)) ([064f0b7](https://github.com/ionut-t/goeditor/commit/064f0b7519db533e0fa1475f1377436a89e1039a))
* **motion:** treat a letter and its combining marks as one character ([#112](https://github.com/ionut-t/goeditor/issues/112)) ([4932745](https://github.com/ionut-t/goeditor/commit/4932745ea76c4f8426f365eb9e5e827dd79e6599))

## [0.14.2](https://github.com/ionut-t/goeditor/compare/v0.14.1...v0.14.2) (2026-10-28)


### Bug Fixes

* **motion:** treat Unicode spaces as blanks for words ([#108](https://github.com/ionut-t/goeditor/issues/108)) ([5cf722e](https://github.com/ionut-t/goeditor/commit/5cf722ece3c4941e2b650edabd61fd22bcb05c57))

## [0.14.1](https://github.com/ionut-t/goeditor/compare/v0.14.0...v0.14.1) (2026-10-28)


### Bug Fixes

* **motion:** move ge from and stop it on empty lines ([#106](https://github.com/ionut-t/goeditor/issues/106)) ([313910c](https://github.com/ionut-t/goeditor/commit/313910c77fad4e948413246df347ec019d2c7a04))
* **repeat:** leave out a backspace that deleted nothing ([#105](https://github.com/ionut-t/goeditor/issues/105)) ([5756879](https://github.com/ionut-t/goeditor/commit/57568792da6450dbb12c8a93a816d3c17bbc3737))
* **repeat:** reselect the span Vim does for visual . ([#107](https://github.com/ionut-t/goeditor/issues/107)) ([205a35e](https://github.com/ionut-t/goeditor/commit/205a35ed107c259b8f065a955a2691ab3cc4c36a))
* **visual:** select both quotes with vi" on empty quotes ([#103](https://github.com/ionut-t/goeditor/issues/103)) ([7390900](https://github.com/ionut-t/goeditor/commit/73909009538d919c774e4cbeab3183d26dfc33db))

## [0.14.0](https://github.com/ionut-t/goeditor/compare/v0.13.0...v0.14.0) (2026-10-27)


### Features

* **core:** search forward for block text objects with no enclosing pair ([#97](https://github.com/ionut-t/goeditor/issues/97)) ([7a71b0f](https://github.com/ionut-t/goeditor/commit/7a71b0fd387b3e7b6c858c18c6be692cfa0c5754))


### Bug Fixes

* **completion:** discard stale autocompletion responses ([#96](https://github.com/ionut-t/goeditor/issues/96)) ([2884275](https://github.com/ionut-t/goeditor/commit/28842757b76923dd7405e76402c8ea13b48ddaa3))
* **core:** apply counts to d$, c$, y$, D, C and case operators on $ ([#95](https://github.com/ionut-t/goeditor/issues/95)) ([0a3b5b0](https://github.com/ionut-t/goeditor/commit/0a3b5b03d386ecc4df11829f2f515a6a2fabc57d))
* **core:** clamp cursor after host edits to prevent invalid state ([#98](https://github.com/ionut-t/goeditor/issues/98)) ([35ac423](https://github.com/ionut-t/goeditor/commit/35ac423ddb586405987e5b25001aa26dec30318b))
* **core:** delete count characters before the cursor with X ([#99](https://github.com/ionut-t/goeditor/issues/99)) ([100e158](https://github.com/ionut-t/goeditor/commit/100e15805b2ac1fba62cbce99de77768a5577131))
* **visual:** preserve anchor when switching between visual modes ([#93](https://github.com/ionut-t/goeditor/issues/93)) ([6c31a06](https://github.com/ionut-t/goeditor/commit/6c31a061f5450b2fb8513f3a764898cfec2c08b6))
* **visual:** put charwise text as its own lines with Vp ([#100](https://github.com/ionut-t/goeditor/issues/100)) ([45a6675](https://github.com/ionut-t/goeditor/commit/45a6675a263a13e919c394dabf91745ebf00510e))
* **visual:** repeat only the delete with . after visual p ([#102](https://github.com/ionut-t/goeditor/issues/102)) ([a0d9768](https://github.com/ionut-t/goeditor/commit/a0d9768874bed72adc0916e8eab9a0aaf4bd988f))
* **visual:** split the line when putting lines over a charwise selection ([#101](https://github.com/ionut-t/goeditor/issues/101)) ([a5824f7](https://github.com/ionut-t/goeditor/commit/a5824f7171a9c17f0692220d879d1edb885d6471))

## [0.13.0](https://github.com/ionut-t/goeditor/compare/v0.12.0...v0.13.0) (2026-10-24)


### Features

* add gx command to open URLs and files ([#91](https://github.com/ionut-t/goeditor/issues/91)) ([370b687](https://github.com/ionut-t/goeditor/commit/370b68782f670c633cb49f575369e73447f07d1d))

## [0.12.0](https://github.com/ionut-t/goeditor/compare/v0.11.5...v0.12.0) (2026-10-23)


### Features

* **core:** implement WORD text objects (iW and aW) ([#86](https://github.com/ionut-t/goeditor/issues/86)) ([033c2bc](https://github.com/ionut-t/goeditor/commit/033c2bcc6fb48a6cbaf737e3185ca680f0500d69))
* **core:** treat unmapped CTRL-H as backspace ([#89](https://github.com/ionut-t/goeditor/issues/89)) ([888178a](https://github.com/ionut-t/goeditor/commit/888178a87c62c57a1fc109c005b12e4c8e5de278))
* **visual:** add 'o'/'O' to swap visual selection ends ([#90](https://github.com/ionut-t/goeditor/issues/90)) ([7b63d8f](https://github.com/ionut-t/goeditor/commit/7b63d8f5048be6675c17f22ba015264499a2e0af))


### Bug Fixes

* **textobject:** correctly implement word text objects with counts and cross-line support ([#88](https://github.com/ionut-t/goeditor/issues/88)) ([24a45d1](https://github.com/ionut-t/goeditor/commit/24a45d10b5ce4e827ee1c3e6ab88d8a02f2f129a))

## [0.11.5](https://github.com/ionut-t/goeditor/compare/v0.11.4...v0.11.5) (2026-10-23)


### Bug Fixes

* **textobject:** skip the indent before a closing bracket in inner block objects ([#85](https://github.com/ionut-t/goeditor/issues/85)) ([4abd2c0](https://github.com/ionut-t/goeditor/commit/4abd2c0f5adbc52fb62451c1b64ae69f6cd4a597))
* **undo:** return the cursor to where the change began on undo and redo ([#83](https://github.com/ionut-t/goeditor/issues/83)) ([f4c5b60](https://github.com/ionut-t/goeditor/commit/f4c5b60da71d6404de0ee2d6e8d54c157954d6a9))

## [0.11.4](https://github.com/ionut-t/goeditor/compare/v0.11.3...v0.11.4) (2026-10-22)


### Bug Fixes

* **charsearch:** make backward search motions (F/T) exclusive ([#79](https://github.com/ionut-t/goeditor/issues/79)) ([f1696de](https://github.com/ionut-t/goeditor/commit/f1696deb1767107fbf3df7c6e3af3081f3dca1b9))
* **core:** align horizontal motion and preferred column with vim ([#77](https://github.com/ionut-t/goeditor/issues/77)) ([6d7b0f4](https://github.com/ionut-t/goeditor/commit/6d7b0f4c3af233bca54281c26a680145e2bbe7fc))
* **core:** align visual mode 'l' motion with Vim behaviour ([#75](https://github.com/ionut-t/goeditor/issues/75)) ([29390c4](https://github.com/ionut-t/goeditor/commit/29390c49487fcbdb1e6666cb9a469c08668e8842))
* **core:** apply Vim's w, e and exclusive-motion rules to operators ([#78](https://github.com/ionut-t/goeditor/issues/78)) ([d348c27](https://github.com/ionut-t/goeditor/commit/d348c27185e61393d740f9dd5f7f98d084a4d93f))
* **motion:** align paragraph motion ({ and }) with Vim behaviour ([#81](https://github.com/ionut-t/goeditor/issues/81)) ([d20bcc8](https://github.com/ionut-t/goeditor/commit/d20bcc853a46b5edb5c23163a9f66168a7c42f30))
* **operator:** correctly handle motions over an empty range ([#80](https://github.com/ionut-t/goeditor/issues/80)) ([8c7628d](https://github.com/ionut-t/goeditor/commit/8c7628d954d450981f9b60121a30327cc2a017f8))
* **textobject:** correctly apply operators to empty inner objects ([#82](https://github.com/ionut-t/goeditor/issues/82)) ([21aba17](https://github.com/ionut-t/goeditor/commit/21aba172da417be48592368a5eca31f8d32e4639))

## [0.11.3](https://github.com/ionut-t/goeditor/compare/v0.11.2...v0.11.3) (2026-10-22)


### Bug Fixes

* **clipboard:** wrap clipboard write error and use VisualLineMode constant ([#67](https://github.com/ionut-t/goeditor/issues/67)) ([0d6750a](https://github.com/ionut-t/goeditor/commit/0d6750a499d0a9e00a684dd0241ebe79669daf32))
* **core:** ensure setting empty content creates a single empty line ([#68](https://github.com/ionut-t/goeditor/issues/68)) ([7ed5f18](https://github.com/ionut-t/goeditor/commit/7ed5f18f07dee16be2c5cd2c35c7c0a103505507))
* **core:** make $ stick to the end of the line, as Vim's curswant MAXCOL ([#73](https://github.com/ionut-t/goeditor/issues/73)) ([bee0e69](https://github.com/ionut-t/goeditor/commit/bee0e696b9a4539d354139bc178529e07f6b0c60))
* **core:** make normal-mode &lt;Home&gt; go to column 0 ([#74](https://github.com/ionut-t/goeditor/issues/74)) ([84b31ec](https://github.com/ionut-t/goeditor/commit/84b31ecb7b0209c04cec00b6ab3c567030dc0572))
* **cursor:** align 'first non-blank' motion with Vim on blank lines ([#69](https://github.com/ionut-t/goeditor/issues/69)) ([ecc539b](https://github.com/ionut-t/goeditor/commit/ecc539b57923344c04edbd1c9ca6c984b5f03807))
* **render/motion:** improve tab rendering and backward word motion ([#70](https://github.com/ionut-t/goeditor/issues/70)) ([7498a06](https://github.com/ionut-t/goeditor/commit/7498a069bb6d934c32c6f8b8388d3d9291deee54))
* **render:** draw the cursor after a full last row at the start of the next row ([#72](https://github.com/ionut-t/goeditor/issues/72)) ([f3173e9](https://github.com/ionut-t/goeditor/commit/f3173e9d2a27e91535df2db0227803eb81796157))
* **render:** keep blanks at wrap points so every cursor column has a cell ([#71](https://github.com/ionut-t/goeditor/issues/71)) ([019fe5d](https://github.com/ionut-t/goeditor/commit/019fe5dd8f6ff85b2ff87ef422aba90849c94f1e))
* **search:** treat titlecase characters as uppercase in smartcase ([#63](https://github.com/ionut-t/goeditor/issues/63)) ([c97d0d2](https://github.com/ionut-t/goeditor/commit/c97d0d2e1f035592b4e26a4e25abf9e3a2960be9))
* **search:** use unicode case-folding for case-insensitive matching ([#65](https://github.com/ionut-t/goeditor/issues/65)) ([005953d](https://github.com/ionut-t/goeditor/commit/005953d215d80f226a619b36ca771abf5816aeeb))
* **search:** wrap inside Find for both directions ([#66](https://github.com/ionut-t/goeditor/issues/66)) ([9057112](https://github.com/ionut-t/goeditor/commit/9057112ca1a0a965700f35271fb9c1972e607a47))

## [0.11.2](https://github.com/ionut-t/goeditor/compare/v0.11.1...v0.11.2) (2026-10-20)


### Bug Fixes

* **completion:** prevent panic when inserting completion with stale cursor ([#58](https://github.com/ionut-t/goeditor/issues/58)) ([a00e743](https://github.com/ionut-t/goeditor/commit/a00e74302747acd1018773d2d056a0bda1e4ffc2))
* **core:** align :w and :wq command behaviour with Vim ([#57](https://github.com/ionut-t/goeditor/issues/57)) ([6fba344](https://github.com/ionut-t/goeditor/commit/6fba34495aacbe341eb80b32ce5862b801adb95b))
* **core:** correct line number command behaviour ([#60](https://github.com/ionut-t/goeditor/issues/60)) ([4686610](https://github.com/ionut-t/goeditor/commit/4686610e94f43ab26317aafcee90781352b2d6c3))
* **paste:** correct cursor position and count handling for paste operations ([#56](https://github.com/ionut-t/goeditor/issues/56)) ([42aca24](https://github.com/ionut-t/goeditor/commit/42aca246b134434e78330a3124804a99162463e9))
* **search:** correct parsing of \c and \C case modifiers ([#59](https://github.com/ionut-t/goeditor/issues/59)) ([b34ea4a](https://github.com/ionut-t/goeditor/commit/b34ea4ad891ca4471f5b00a421fabc9f61d1462c))
* **search:** ensure correct rune-based column indexing for multi-byte text ([#62](https://github.com/ionut-t/goeditor/issues/62)) ([5434eb3](https://github.com/ionut-t/goeditor/commit/5434eb3dadd17a66c1c2abe3cb0a246c91ac5754))
* **search:** honour smart case option during search ([#61](https://github.com/ionut-t/goeditor/issues/61)) ([cb0126e](https://github.com/ionut-t/goeditor/commit/cb0126e35477c86c2bde2f936519f116435d13ba))
* **visual:** normalise cursor state after visual operators ([#54](https://github.com/ionut-t/goeditor/issues/54)) ([089144f](https://github.com/ionut-t/goeditor/commit/089144fd4c76c8195a370e1a80bb7c4291a5d2d0))

## [0.11.1](https://github.com/ionut-t/goeditor/compare/v0.11.0...v0.11.1) (2026-10-19)


### Bug Fixes

* **motion:** align vertical movement on shorter lines with Vim behaviour ([#50](https://github.com/ionut-t/goeditor/issues/50)) ([b138efe](https://github.com/ionut-t/goeditor/commit/b138efe64509ecb7418fa2801993a725519db09a))
* **paste:** correctly handle paste failures from clipboard errors ([#52](https://github.com/ionut-t/goeditor/issues/52)) ([e6a7284](https://github.com/ionut-t/goeditor/commit/e6a72849357c7014ce838526a541b53135b070d8))

## [0.11.0](https://github.com/ionut-t/goeditor/compare/v0.10.1...v0.11.0) (2026-10-19)


### ⚠ BREAKING CHANGES

* Removed the deprecated KeyCtrlD, KeyCtrlU, KeyCtrlN, KeyCtrlP, KeyCtrlY and KeyCtrlE key codes (use Ctrl('d') or KeyEvent{Rune: 'd', Modifiers: ModCtrl}), Cursor.ScrollUp and Cursor.ScrollDown (use Editor.ScrollHalfPage), and Highlighter.InvalidateLine (use InvalidateCache).
* **core:** Cursor motion methods no longer take an availableWidth parameter. This affects MoveLeft, MoveRight, MoveUp, MoveDown, MoveDownToFirstNonBlank, MoveLeftOrUp, MoveRightOrDown, MoveToLineEnd, MoveToAfterLineEnd, MoveToFirstNonBlank, MoveToBufferEnd, MoveWordForward, MoveWordBackward, MoveWordToEnd and MoveWordToEndBackward.

### Bug Fixes

* **core:** keep the full column for j and k ([ccd80ff](https://github.com/ionut-t/goeditor/commit/ccd80ffe503c879d5c5e60bef5cb8cc9792b8c3b))


### Code Refactoring

* remove deprecated APIs and constants ([80f54aa](https://github.com/ionut-t/goeditor/commit/80f54aa5c5f26d164219c42a630247ea41e0305d))

## [0.10.1](https://github.com/ionut-t/goeditor/compare/v0.10.0...v0.10.1) (2026-10-19)


### Bug Fixes

* **core:** match Vim's whichwrap for h, l and arrow keys ([#46](https://github.com/ionut-t/goeditor/issues/46)) ([bb95689](https://github.com/ionut-t/goeditor/commit/bb95689f6e62b28e29f87ef3e7502822bd0a5e02))
* **core:** pass available width during horizontal cursor movements ([#43](https://github.com/ionut-t/goeditor/issues/43)) ([102f5f4](https://github.com/ionut-t/goeditor/commit/102f5f4addc6a31b1b43e226b2196a53704c69d5))
* **visual:** exit visual mode and update cursor position after yank ([#45](https://github.com/ionut-t/goeditor/issues/45)) ([63ea7b7](https://github.com/ionut-t/goeditor/commit/63ea7b7d2c4e1514d5cb1d21701ab58cecfeca18))

## [0.10.0](https://github.com/ionut-t/goeditor/compare/v0.9.0...v0.10.0) (2026-10-19)


### Features

* **core:** add support for insert counts and visual mode repeat ([#42](https://github.com/ionut-t/goeditor/issues/42)) ([ce96805](https://github.com/ionut-t/goeditor/commit/ce9680563a4e5d7c6e1f8e212683264e4daf395e))
* **core:** implement repeat change with dot command ([#38](https://github.com/ionut-t/goeditor/issues/38)) ([65a4052](https://github.com/ionut-t/goeditor/commit/65a40527c5b6ef98af15b98b816965297a289598))


### Bug Fixes

* **core:** clear pending count when editing commands are refused ([#40](https://github.com/ionut-t/goeditor/issues/40)) ([4131a54](https://github.com/ionut-t/goeditor/commit/4131a54cfb2cbf0f05357250315188f067c74678))
* **core:** match Vim for unbound Ctrl and Alt keys ([#41](https://github.com/ionut-t/goeditor/issues/41)) ([0708597](https://github.com/ionut-t/goeditor/commit/0708597062cda722ad265de682c1f1f3fa2a8e2b))

## [0.9.0](https://github.com/ionut-t/goeditor/compare/v0.8.2...v0.9.0) (2026-10-18)


### ⚠ BREAKING CHANGES

* **core:** hosts must update for the new undo API.
    - `Undo`, `Redo` and `UndoLine` return `[]core.TextEdit` instead of the buffer content.
    - `UndoSignal`/`RedoSignal`/`UndoLineSignal.Value()` return `[]TextEdit`.
    - `UndoMsg`/`RedoMsg`/`UndoLineMsg` carry `Edits` instead of `ContentBefore` (call `GetCurrentContent()` if you need the text).
    - `SaveHistory()` is removed: the editor closes undo steps itself.
    - `*EditorError` now implements `error`, so `Error()` returns a `string`; use `Err()` for the wrapped error.
    - `ErrorMsg.Error` holds the `*core.EditorError` itself rather than the error it wraps. The message is the same, and `errors.Is`/`errors.As` reach the wrapped error.

### Features

* **core:** return text edits from undo, redo and undo-line ([bca0f96](https://github.com/ionut-t/goeditor/commit/bca0f96c0470f22edf46250d8c9d414ae2292f85))
* **undo:** implement delta-based undo and redo system ([#33](https://github.com/ionut-t/goeditor/issues/33)) ([71de9ef](https://github.com/ionut-t/goeditor/commit/71de9ef1abc08b10044d50a3cdfe74543cc3b564))


### Bug Fixes

* **undo:** keep cursor inside the text after a corrupt undo ([#36](https://github.com/ionut-t/goeditor/issues/36)) ([968fd86](https://github.com/ionut-t/goeditor/commit/968fd8686f4177035a0d3b585c4e4545a9b88248))

## [0.8.2](https://github.com/ionut-t/goeditor/compare/v0.8.1...v0.8.2) (2026-10-17)


### Bug Fixes

* **core:** compose pre-operator and post-operator counts ([#29](https://github.com/ionut-t/goeditor/issues/29)) ([4ba0346](https://github.com/ionut-t/goeditor/commit/4ba034699b303ab90a656db5851861c6df4cfb0d))
* **core:** empty line range on linewise change operations ([#32](https://github.com/ionut-t/goeditor/issues/32)) ([14890e7](https://github.com/ionut-t/goeditor/commit/14890e7a4944bb8bb944618de520e8f45c162c9f))

## [0.8.1](https://github.com/ionut-t/goeditor/compare/v0.8.0...v0.8.1) (2026-10-16)


### Bug Fixes

* **charsearch:** preserve last character search across mode switches ([#26](https://github.com/ionut-t/goeditor/issues/26)) ([845a05a](https://github.com/ionut-t/goeditor/commit/845a05a57c268695cba862af3fe0abaaba0cb634))
* **core:** handle Enter key motion with count correctly ([#25](https://github.com/ionut-t/goeditor/issues/25)) ([fce3804](https://github.com/ionut-t/goeditor/commit/fce38045d384055cc5c9b6ad2dfd502220393692))
* **core:** handle line count for G motion and operators ([#23](https://github.com/ionut-t/goeditor/issues/23)) ([3e336c5](https://github.com/ionut-t/goeditor/commit/3e336c55f09b301ca1372aa2c0fffe8b24c3af9d))
* **core:** step cursor left when exiting insert mode ([#27](https://github.com/ionut-t/goeditor/issues/27)) ([de90309](https://github.com/ionut-t/goeditor/commit/de90309e989f173cd3866d2c1f6d118ba114cc96))

## [0.8.0](https://github.com/ionut-t/goeditor/compare/v0.7.0...v0.8.0) (2026-10-15)


### Features

* **scrolling:** add Vim-like scrolling commands and behaviour ([#14](https://github.com/ionut-t/goeditor/issues/14)) ([5dcd8e4](https://github.com/ionut-t/goeditor/commit/5dcd8e4d902f5e165280082f6067e75dd57b80a1))


### Bug Fixes

* **highlighter:** invalidate full token cache on content change ([#20](https://github.com/ionut-t/goeditor/issues/20)) ([4a0a10b](https://github.com/ionut-t/goeditor/commit/4a0a10bfb51dba74b46965d844dfce5f61b4cb38))
* **highlighter:** preserve style cache during token cache invalidation ([#16](https://github.com/ionut-t/goeditor/issues/16)) ([2d6c68d](https://github.com/ionut-t/goeditor/commit/2d6c68de36c17ad49efe2430dc0a19c75ad19e40))
* **highlighter:** stop tokeniseRange writing past its range ([#21](https://github.com/ionut-t/goeditor/issues/21)) ([ef1c572](https://github.com/ionut-t/goeditor/commit/ef1c5722038bee6f703e30f86d925de072df1bb3))
* **layout:** preserve tabs and non-space whitespace during line wrapping ([#17](https://github.com/ionut-t/goeditor/issues/17)) ([eacbfe4](https://github.com/ionut-t/goeditor/commit/eacbfe450cc05aeb689cdb827767497bd07d280a))


### Performance Improvements

* **layout:** optimise grapheme cluster iteration ([#19](https://github.com/ionut-t/goeditor/issues/19)) ([cccde1e](https://github.com/ionut-t/goeditor/commit/cccde1eabe6a6bdb3c94193d8f889937a54d344f))
* **layout:** optimise rune counting in visual layout generation ([#18](https://github.com/ionut-t/goeditor/issues/18)) ([ee414a9](https://github.com/ionut-t/goeditor/commit/ee414a93ae347d7b6bfc58e73a661f25ccfac463))

## [0.7.0](https://github.com/ionut-t/goeditor/compare/v0.6.1...v0.7.0) (2026-10-10)


### Features

* **editor:** add command line height control and shared status row ([#12](https://github.com/ionut-t/goeditor/issues/12)) ([c684944](https://github.com/ionut-t/goeditor/commit/c68494413089751e0d3bd617fa137dc05893ac48))

## [0.6.1](https://github.com/ionut-t/goeditor/compare/v0.6.0...v0.6.1) (2026-10-10)


### Bug Fixes

* **render:** ensure immediate redraw after programmatic state changes ([#10](https://github.com/ionut-t/goeditor/issues/10)) ([ff34a8b](https://github.com/ionut-t/goeditor/commit/ff34a8b60361fe04785a9aae3b9865c25eeea3c7))

## [0.6.0](https://github.com/ionut-t/goeditor/compare/v0.5.0...v0.6.0) (2026-08-15)


### ⚠ BREAKING CHANGES

* **core:** The `U` key in normal mode has been changed from redo to its standard Vim behaviour: undoing all recent changes on the last-changed line. Redo is now mapped to `<C-r>`.

### Features

* **core:** vim-style key remapping ([#6](https://github.com/ionut-t/goeditor/issues/6)) ([d668dc8](https://github.com/ionut-t/goeditor/commit/d668dc861c8660a509ba245fdc55a6433a5c401d))

## [0.5.0](https://github.com/ionut-t/goeditor/compare/v0.4.16...v0.5.0) (2026-07-25)


### Features

* **core:** implement missing vim motions and operators ([#3](https://github.com/ionut-t/goeditor/issues/3)) ([f0e4cbe](https://github.com/ionut-t/goeditor/commit/f0e4cbec6e9c542eb7ca4ab4e6ed060b13133ed8))
