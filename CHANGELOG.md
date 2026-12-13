# Changelog

## [1.1.1](https://github.com/edycutjong/whogoes/compare/v1.1.0...v1.1.1) (2026-12-13)


### Documentation

* link the dev.to write-up ([1585941](https://github.com/edycutjong/whogoes/commit/1585941be9b26cbb7ccab1c3008a8accdd80cde2))
* link the DoraHacks BUIDL page and the launch post on X ([d454685](https://github.com/edycutjong/whogoes/commit/d4546853e10a92f3775e804ddf87b8a24b8f65ee))
* **readme:** launch badges for the hackathon, BUIDL, dev.to write-up and X post; tests badge 95 go ([3584903](https://github.com/edycutjong/whogoes/commit/35849036ce39aa68a160adf6dc970ebf3ddbbc53))
* **readme:** use the animated hero ([770683c](https://github.com/edycutjong/whogoes/commit/770683cc49005b6a42723a464c129ff31cc50a7d))

## [1.1.0](https://github.com/edycutjong/whogoes/compare/v1.0.4...v1.1.0) (2026-12-13)


### Features

* **site:** judge's page at /judge/ and JUDGE.md; the site moves to whogoes.edycu.dev ([d738086](https://github.com/edycutjong/whogoes/commit/d738086e5a2a8ab60656b1222bbc88060891edfc))


### Bug Fixes

* **audit:** a2a r08: --resume re-runs a row whose fix proof the lane failed to judge ([0e8a5ce](https://github.com/edycutjong/whogoes/commit/0e8a5ce4b6214b7241f9e18c82484edb607a6674))
* **audit:** a2a r08: rule 5 reads observations; a disputed baseline greys P1; object ids normalised per clone ([4bc0528](https://github.com/edycutjong/whogoes/commit/4bc0528a75a143361eeb9db6f2e540e23a206508))
* **ci:** a2a r07: the onyx-1 check pins the registry version and the curator count, never the permissionless total ([8d8b8d8](https://github.com/edycutjong/whogoes/commit/8d8b8d8b686e6883f0793e22ef4277d98072512f))
* **ci:** the onyx-1 liveness check ends in warnings within 15 minutes when the testnet does not answer ([a1223de](https://github.com/edycutjong/whogoes/commit/a1223de4d04eb180bd06109be2ebccf6123e3565))
* **classify:** a2a r08: a target crash on a borrow row's hop is non-crossing-guarded, not infra-failure ([03b6ab8](https://github.com/edycutjong/whogoes/commit/03b6ab88db5fe7e235dfff4a8af9e15f73f7c693))
* **classify:** a2a r08: the lure is judged on caller-keyed writers and unnamed refusals; red needs two different clones ([1db71d2](https://github.com/edycutjong/whogoes/commit/1db71d2feaaad6b5efccc47e9caf240def25ae89))
* **deploy:** a2a r07: raw receipts are named for the whole pkgpath; a race retry keeps both attempts ([8562afd](https://github.com/edycutjong/whogoes/commit/8562afdc1f965443f1ca8fd3637a36cb1c3b7ca0))
* **docs:** only taproom's last SetBarkeep clone stayed inert; the evidence index names the v1.0.4 freeze and the onyx-1 run ([c0aa041](https://github.com/edycutjong/whogoes/commit/c0aa041dc0d768b389e4083561eb2a1221fd7766))
* **docs:** taproom did not finish on onyx-1; the p/whogoes approver cause is an inference ([df0d3ec](https://github.com/edycutjong/whogoes/commit/df0d3ecd1eccdb3f199fc920e0efea7d09d12309))
* **file:** a2a r08: the filing kind follows the target; a failed broadcast is never kept as filed-&lt;lane&gt;; borrow rows keep their signature ([8ca008b](https://github.com/edycutjong/whogoes/commit/8ca008bc48a8f1ac1c3dec9575b0400366572400))
* **gnokey:** a2a r07: a refusal is attributed only from the VM's own stack block; reads are killed after 30 s ([0caacaf](https://github.com/edycutjong/whogoes/commit/0caacaf438ea40cb88d1e7d1feea2e8e54570f0e))
* **probe:** a2a r07: the admin-name heuristics no longer carry a sample's role name ([353d989](https://github.com/edycutjong/whogoes/commit/353d9894f0f3ee124fa3f893b428486fcc305821))
* **probe:** a2a r07: the fixer names a "_" realm parameter, binds the variable the check compares, and emits code that parses ([bb1f316](https://github.com/edycutjong/whogoes/commit/bb1f316a7d7b1534ba0a70f3e2a889ed2813dab5))
* **refusal:** a2a r08: a Has method the realm declares on its own type is not proven identity ([546bf67](https://github.com/edycutjong/whogoes/commit/546bf67dbc7d73fd75479bee245fbb769d6b66b0))
* **refusal:** a2a r08: no green from a re-bound local, an untypeable Has receiver, or a helper handed the sender's argument ([7318fa0](https://github.com/edycutjong/whogoes/commit/7318fa0a17f4ee1ccdf9f016e41ae927bbadb341))
* **release:** a2a r08: go test is a job every binaries leg needs, not a step in one leg ([bc1c68d](https://github.com/edycutjong/whogoes/commit/bc1c68d22eab8eb234aeb4564cd5de1552e58620))
* **release:** a2a r08: test the tagged commit before publishing, pin the toolchain, never replace a published archive ([074a8ac](https://github.com/edycutjong/whogoes/commit/074a8ace2521dd38320b2620022fe4c83c651c88))
* **site:** judge page leads with a 30-second read and paints under the LCP gate ([e5910de](https://github.com/edycutjong/whogoes/commit/e5910de12b4bdcb393c2c1a6683caa86e50341c9))
* **site:** the judge's page links the public deploy workflow, not the deployments page (404 when logged out) ([2df5457](https://github.com/edycutjong/whogoes/commit/2df545791b69e4a4d070401febe92ca797620694))


### Documentation

* 12 s b-roll loop at the top of See it in Action (live onyx-1 registry home + gnoscan receipt) ([530a767](https://github.com/edycutjong/whogoes/commit/530a76762a80f75cfb9fdedf5b39e81c1688683b))
* a2a r07: p/whogoes' inert state is a committed chain record; the fix proof names its two clones; the claim says "it can reproduce" ([6aca5ad](https://github.com/edycutjong/whogoes/commit/6aca5ad5b3057059acc9954a024fe520037d9d47))
* a2a r08: rule-5 control row, own-type Has, height-write limit, 93 Go tests ([b44ddf9](https://github.com/edycutjong/whogoes/commit/b44ddf990e271de7ecf054a062c5edc492829c67))
* a2a r08: the round's rules in the README's controls table; 86 Go tests; the freeze note lists what HEAD adds over v1.0.4 ([5208868](https://github.com/edycutjong/whogoes/commit/5208868aa24db6a38aa709177d301c935122ee89))
* a2a r09: limit 9 says what a community filing shows ([8a4af92](https://github.com/edycutjong/whogoes/commit/8a4af92a9d4023fe7b7fe5b252a045a01f9305f7))
* a2a r09: one knock rule, one red rule; coverage counts the bug class; video index; claim names the category ([5756010](https://github.com/edycutjong/whogoes/commit/5756010ebc202581b3a4decdc6966a2e88008504))
* a2a r10: hashes identify the knocks, two fixed clones say so, onyx-1 outage on record ([7ace2e1](https://github.com/edycutjong/whogoes/commit/7ace2e1ab73b572ef8dc5db9cd796fbb5e718b43))
* comparison names what Bouncer, WardScan, CrossCheck and Crucible cover ([0992b33](https://github.com/edycutjong/whogoes/commit/0992b33184fe81a394ec9f4aca1b82ea896283d8))
* **evidence:** a2a r07: the approver controls are a committed chain record, not a claim about receipts we did not keep ([a4e3196](https://github.com/edycutjong/whogoes/commit/a4e319613ee86c21d674579f84cd84a6810f93e6))
* **evidence:** gnoweb page bodies of the onyx-1 registry path (13 Dec 08:40 UTC) ([832655a](https://github.com/edycutjong/whogoes/commit/832655a53acd7e76afc086509dc865d37293e6d4))
* **evidence:** read-only onyx-1 captures of the registry home and the gnoscan receipt (13 Dec 07:49 UTC) ([f96039f](https://github.com/edycutjong/whogoes/commit/f96039f7a4dcbc817796aea1646899aba2ca24ee))
* **site:** a2a r08: the real path builds from source; rebuilt at b44ddf9 ([82c5e4f](https://github.com/edycutjong/whogoes/commit/82c5e4f0611e994244687e82bc4d9339b2337953))
* **site:** a2a r09: judge page answers the panel: version map, video index, source build named as such ([1d1c560](https://github.com/edycutjong/whogoes/commit/1d1c560700f13b70330d7a4548ecd3fdde9d6281))
* **site:** a2a r10: the judge's page cites the two onyx-1 readbacks ([f0c1c0b](https://github.com/edycutjong/whogoes/commit/f0c1c0ba9f7c1933e7ed91e3c9c1541672e77526))
* **site:** a2a r10: two fixed clones everywhere, the outage on record, limits that bound a green ([af8c0c5](https://github.com/edycutjong/whogoes/commit/af8c0c5b26539ad39137765cfae308fb9affea94))
* **site:** landing ledes under 55 words, the clone-only safety note kept whole ([f74871b](https://github.com/edycutjong/whogoes/commit/f74871be5cea74212aa6891704228a3778348b05))
