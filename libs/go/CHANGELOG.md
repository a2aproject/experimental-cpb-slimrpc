# Changelog

## [0.5.3](https://github.com/agntcy/slim-a2a-go/compare/v0.5.2...v0.5.3) (2026-12-02)


### Bug Fixes

* cancel the slimrpc stream when a consumer stops ranging early ([7c0d361](https://github.com/agntcy/slim-a2a-go/commit/7c0d361f8b9bd188e63e5a1aeb6d5ab060a40b9e))
* **deps:** upgrade to slim-bindings-go v3.5.0 and slimrpc plugin 3.1.0 ([7c0d361](https://github.com/agntcy/slim-a2a-go/commit/7c0d361f8b9bd188e63e5a1aeb6d5ab060a40b9e))

## [0.5.2](https://github.com/agntcy/slim-a2a-go/compare/v0.5.1...v0.5.2) (2026-10-18)


### Bug Fixes

* **deps:** upgrade to slim-bindings-go v3.3.6 ([#38](https://github.com/agntcy/slim-a2a-go/issues/38)) ([5dad2d2](https://github.com/agntcy/slim-a2a-go/commit/5dad2d256ed55f061799bb9ab446800bc2bf4ffc))
* refresh the darwin LDFLAGS note for slim-bindings-go v3.3.6 ([#39](https://github.com/agntcy/slim-a2a-go/issues/39)) ([2c16e51](https://github.com/agntcy/slim-a2a-go/commit/2c16e515bc9ba82e4f9d7f0ff231b34596a26cde))

## [0.5.1](https://github.com/agntcy/slim-a2a-go/compare/v0.5.0...v0.5.1) (2026-10-16)


### Bug Fixes

* **deps:** upgrade to slim-bindings-go v3.3.3 ([#36](https://github.com/agntcy/slim-a2a-go/issues/36)) ([672a7dd](https://github.com/agntcy/slim-a2a-go/commit/672a7dd7a312493b3d7ca6d5002fb73061877ec5)), closes [#35](https://github.com/agntcy/slim-a2a-go/issues/35)

## [0.5.0](https://github.com/agntcy/slim-a2a-go/compare/v0.4.0...v0.5.0) (2026-10-15)


### ⚠ BREAKING CHANGES

* upgrade to slim-bindings-go v3 and expose the verified caller ([#33](https://github.com/agntcy/slim-a2a-go/issues/33))

### Features

* upgrade to slim-bindings-go v3 and expose the verified caller ([#33](https://github.com/agntcy/slim-a2a-go/issues/33)) ([b5443e4](https://github.com/agntcy/slim-a2a-go/commit/b5443e46a2b8656282433496f1d8b9d62ba58173)), closes [#32](https://github.com/agntcy/slim-a2a-go/issues/32)

## [0.4.0](https://github.com/agntcy/slim-a2a-go/compare/v0.3.0...v0.4.0) (2026-10-13)


### Features

* openssf scoreboard implementation ([#22](https://github.com/agntcy/slim-a2a-go/issues/22)) ([abb20a4](https://github.com/agntcy/slim-a2a-go/commit/abb20a4223e9dd6a19224b9e5ab0b1359b8403cc))


### Bug Fixes

* bump openssf score ([#25](https://github.com/agntcy/slim-a2a-go/issues/25)) ([e0d00c7](https://github.com/agntcy/slim-a2a-go/commit/e0d00c770bf93c5c5e1c2cb541d8539c2e45fe07))
* **deps:** bump golang.org/x/net to v0.60.0 ([#31](https://github.com/agntcy/slim-a2a-go/issues/31)) ([ecd0dc7](https://github.com/agntcy/slim-a2a-go/commit/ecd0dc7d2f288908bdf846ed61271a3796c3adc6))

## [0.3.0](https://github.com/agntcy/slim-a2a-go/compare/v0.2.0...v0.3.0) (2026-08-17)


### Features

* bump slim-bindings version ([#17](https://github.com/agntcy/slim-a2a-go/issues/17)) ([ac58822](https://github.com/agntcy/slim-a2a-go/commit/ac58822588fcb66b44f2e4211a3892fb8d02801e))


### Bug Fixes

* release config ([#19](https://github.com/agntcy/slim-a2a-go/issues/19)) ([550a75c](https://github.com/agntcy/slim-a2a-go/commit/550a75c6665888f21b174de01daf534d479c9781))

## [0.2.0](https://github.com/agntcy/slim-a2a-go/compare/v0.1.1...v0.2.0) (2026-04-08)


### ⚠ BREAKING CHANGES

* upgrade a2a-go to v2 and add dual-version SLIM RPC support (v0.3.x + v1.0.0)

### Features

* upgrade a2a-go to v2 and add dual-version SLIM RPC support (v0.3.x + v1.0.0) ([972ee82](https://github.com/agntcy/slim-a2a-go/commit/972ee82fb88002ac8b288874f9a14718296eb767))

## [0.1.1](https://github.com/agntcy/slim-a2a-go/compare/v0.1.0...v0.1.1) (2026-03-10)


### Features

* **a2aclient:** add WithSLIMRPCTransport factory option ([#8](https://github.com/agntcy/slim-a2a-go/issues/8)) ([39cf98c](https://github.com/agntcy/slim-a2a-go/commit/39cf98c80278e8d700b3a7f422ef9cb5e0e11bd7))


### Bug Fixes

* **a2aclient:** rename SLIMProtocol identifier to "slimrpc" ([#7](https://github.com/agntcy/slim-a2a-go/issues/7)) ([e24fd16](https://github.com/agntcy/slim-a2a-go/commit/e24fd16b1e7f77ee394f609ae2be4eaf544661a2))

## 0.1.0 (2026-03-02)


### Features

* implement SLIM A2A client transport, server handler, and echo agent example ([#1](https://github.com/agntcy/slim-a2a-go/issues/1)) ([245fd76](https://github.com/agntcy/slim-a2a-go/commit/245fd76ab290dec6e6937447fd26f917421d9dab))
* initalise the go module ([b5d9bf5](https://github.com/agntcy/slim-a2a-go/commit/b5d9bf5cbc3c965e751814367425258fbfe36379))


### Miscellaneous Chores

* release 0.1.0 ([#6](https://github.com/agntcy/slim-a2a-go/issues/6)) ([963a509](https://github.com/agntcy/slim-a2a-go/commit/963a509b467baa6fb22bbec46dfa2ed939eb45e3))
