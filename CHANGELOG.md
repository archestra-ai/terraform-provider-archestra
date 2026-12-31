# Changelog

## [4.13.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v4.12.0...v4.13.0) (2026-12-31)


### Features

* grant agents and knowledge resources to OAuth clients ([#394](https://github.com/archestra-ai/terraform-provider-archestra/issues/394)) ([29a1861](https://github.com/archestra-ai/terraform-provider-archestra/commit/29a1861b3f56541a373f24afdd5441b69f2a15c5))
* name node pool attributes node_pool and add mcp_server_namespace; sync platform API to 1.6.0-rc.13 ([#396](https://github.com/archestra-ai/terraform-provider-archestra/issues/396)) ([2b7b0a0](https://github.com/archestra-ai/terraform-provider-archestra/commit/2b7b0a0dc3faabd7798cd030b75920b45bd78048))


### Bug Fixes

* document who takes over what a deleted service account created, and model pools for Agent Runtime agents ([#398](https://github.com/archestra-ai/terraform-provider-archestra/issues/398)) ([d89a40e](https://github.com/archestra-ai/terraform-provider-archestra/commit/d89a40e36c69f3927a47d6ddfa336085cfc85666))

## [4.12.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v4.11.0...v4.12.0) (2026-12-29)


### Features

* add node pool and namespace settings to environments, agents and organization settings; sync platform API to 1.6.0-rc.11 ([#391](https://github.com/archestra-ai/terraform-provider-archestra/issues/391)) ([1ccb542](https://github.com/archestra-ai/terraform-provider-archestra/commit/1ccb5421400458b0e8467dc66026359a81134fc1))
* run the organization default model and guardrails annotator on a model pool; sync platform API to 1.6.0-rc.10 ([#392](https://github.com/archestra-ai/terraform-provider-archestra/issues/392)) ([87404b3](https://github.com/archestra-ai/terraform-provider-archestra/commit/87404b31fa7ff01c422811b01d031cb08b0a5dec))

## [4.11.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v4.10.0...v4.11.0) (2026-12-25)


### Features

* accept the antigravity plugin client type; sync platform API to 1.6.0-rc.9 ([#385](https://github.com/archestra-ai/terraform-provider-archestra/issues/385)) ([0615e04](https://github.com/archestra-ai/terraform-provider-archestra/commit/0615e04e1921a21fb905e8f91a68adeb5dfea918))
* fill an MCP registry entry's secret variable from a credential ([#388](https://github.com/archestra-ai/terraform-provider-archestra/issues/388)) ([e23a805](https://github.com/archestra-ai/terraform-provider-archestra/commit/e23a80556dbed5963a8125bef9fb960a010a6166))

## [4.10.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v4.9.0...v4.10.0) (2026-12-24)


### Features

* site notification tone and link; sync platform API to 1.6.0-rc.8 ([#383](https://github.com/archestra-ai/terraform-provider-archestra/issues/383)) ([9be715a](https://github.com/archestra-ai/terraform-provider-archestra/commit/9be715a1244ab62e698c4f1d7e35ce15d09efe5b))

## [4.9.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v4.8.0...v4.9.0) (2026-12-23)


### Features

* add archestra_webhook_trigger resource ([#378](https://github.com/archestra-ai/terraform-provider-archestra/issues/378)) ([48bc1f3](https://github.com/archestra-ai/terraform-provider-archestra/commit/48bc1f346fef8641d7a2de706fe3f55fe89afae5))

## [4.8.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v4.7.0...v4.8.0) (2026-12-23)


### Features

* add labels to roles, schedules, credentials and Slack agent bots ([#379](https://github.com/archestra-ai/terraform-provider-archestra/issues/379)) ([c79f9d1](https://github.com/archestra-ai/terraform-provider-archestra/commit/c79f9d128440780e3ec5dfea67877ca975ada3e2))

## [4.7.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v4.6.0...v4.7.0) (2026-12-21)


### Features

* set secrets of 12 more resources without storing them in state ([#375](https://github.com/archestra-ai/terraform-provider-archestra/issues/375)) ([c73e7f5](https://github.com/archestra-ai/terraform-provider-archestra/commit/c73e7f5f8204c4f34a4ebea247d307b82f816c1b))

## [4.6.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v4.5.0...v4.6.0) (2026-12-21)


### Features

* manage Agent Runtime access policies ([#372](https://github.com/archestra-ai/terraform-provider-archestra/issues/372)) ([838d0de](https://github.com/archestra-ai/terraform-provider-archestra/commit/838d0de4797ea612f4d900cacae84945952ad00d))
* set Slack agent bot secrets and MCP server environment values without storing them in state ([#373](https://github.com/archestra-ai/terraform-provider-archestra/issues/373)) ([22691ba](https://github.com/archestra-ai/terraform-provider-archestra/commit/22691ba7b8d6b70d9e6685b8f7f08e55253143be))


### Bug Fixes

* **chatops:** accept a Slack agent bot without write-only secrets ([#374](https://github.com/archestra-ai/terraform-provider-archestra/issues/374)) ([56042fe](https://github.com/archestra-ai/terraform-provider-archestra/commit/56042fe54c856f89877ef519979744e45e907b78))


### Dependencies

* **terraform:** bump the terraform-go-dependencies group across 1 directory with 2 updates ([#363](https://github.com/archestra-ai/terraform-provider-archestra/issues/363)) ([bcf2cb3](https://github.com/archestra-ai/terraform-provider-archestra/commit/bcf2cb3813b000a8421c8dcac9b590dfb640e5fe))

## [4.5.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v4.4.0...v4.5.0) (2026-12-20)


### Features

* **credential:** set an organization value without storing it in state ([#368](https://github.com/archestra-ai/terraform-provider-archestra/issues/368)) ([2ba5db9](https://github.com/archestra-ai/terraform-provider-archestra/commit/2ba5db9e882fe13d8319cdd0c786456062669fa9))
* sync platform API to 1.6.0-rc.6: filesystem blob providers, organization file storage and MCP sharing across environments ([#365](https://github.com/archestra-ai/terraform-provider-archestra/issues/365)) ([c03f353](https://github.com/archestra-ai/terraform-provider-archestra/commit/c03f353c73932df45070f679f3dee0950f7bb65a))


### Dependencies

* bump the github-actions-dependencies group across 1 directory with 6 updates ([#364](https://github.com/archestra-ai/terraform-provider-archestra/issues/364)) ([0685ea3](https://github.com/archestra-ai/terraform-provider-archestra/commit/0685ea30010984aee27525e9c12aae588666073e))

## [4.4.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v4.3.0...v4.4.0) (2026-12-19)


### Features

* sync platform API to 1.6.0-rc.5: workload identity providers, any-agent federated credentials and Workload Authorization Grant sign-in ([#361](https://github.com/archestra-ai/terraform-provider-archestra/issues/361)) ([30cff4b](https://github.com/archestra-ai/terraform-provider-archestra/commit/30cff4b239a7f531b14c633d291399526e124d45))


### Bug Fixes

* deprecate organization settings connection_app_enabled; sync platform API to 1.6.0-rc.4 ([#359](https://github.com/archestra-ai/terraform-provider-archestra/issues/359)) ([0c2349d](https://github.com/archestra-ai/terraform-provider-archestra/commit/0c2349dcab4fc8ee4069d333b7a661574a28e219))

## [4.3.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v4.2.0...v4.3.0) (2026-12-18)


### Features

* **service-account:** act on behalf of a person ([#357](https://github.com/archestra-ai/terraform-provider-archestra/issues/357)) ([6eb54a7](https://github.com/archestra-ai/terraform-provider-archestra/commit/6eb54a702d499a4cb0071b2d3257708e81c86c85))

## [4.2.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v4.1.0...v4.2.0) (2026-12-17)


### Features

* sync platform API to 1.6.0-rc.3: unpriced-model blocking, Vertex AI settings, A2A trace mode and web crawler basic auth ([#355](https://github.com/archestra-ai/terraform-provider-archestra/issues/355)) ([67a5da2](https://github.com/archestra-ai/terraform-provider-archestra/commit/67a5da2f53b12a860522248e2310be83808102a4))

## [4.1.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v4.0.0...v4.1.0) (2026-12-16)


### Features

* **built_in_agent:** add permissions ([#353](https://github.com/archestra-ai/terraform-provider-archestra/issues/353)) ([97c3e18](https://github.com/archestra-ai/terraform-provider-archestra/commit/97c3e18ddc6f587d4ed9d39a0d67294337ad9e9f))

## [4.0.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.22.1...v4.0.0) (2026-12-16)


### ⚠ BREAKING CHANGES

* sync platform API to 1.6.0-rc.2: per-team permission grants, Azure Entra identity and republished MCP skills ([#351](https://github.com/archestra-ai/terraform-provider-archestra/issues/351))

### Features

* sync platform API to 1.6.0-rc.2: per-team permission grants, Azure Entra identity and republished MCP skills ([#351](https://github.com/archestra-ai/terraform-provider-archestra/issues/351)) ([7801d3c](https://github.com/archestra-ai/terraform-provider-archestra/commit/7801d3c37115245ebc9b27be2a46922c4b9cc924))

## [3.22.1](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.22.0...v3.22.1) (2026-12-15)


### Bug Fixes

* **built_in_agent:** find the agent among built-in agents only ([#349](https://github.com/archestra-ai/terraform-provider-archestra/issues/349)) ([fde58ae](https://github.com/archestra-ai/terraform-provider-archestra/commit/fde58aee7fa4ab55e59bcbd3cebd1c6787090cca))

## [3.22.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.21.0...v3.22.0) (2026-12-15)


### Features

* let archestra_schedule omit name for a platform-chosen one; sync platform API to 1.6.0-rc.1 ([#346](https://github.com/archestra-ai/terraform-provider-archestra/issues/346)) ([567860e](https://github.com/archestra-ai/terraform-provider-archestra/commit/567860ee73dd1e6bb4175b90dd8265de8dd19f3e))
* set the guardrails annotator's model on archestra_organization_settings ([#348](https://github.com/archestra-ai/terraform-provider-archestra/issues/348)) ([6fcfa89](https://github.com/archestra-ai/terraform-provider-archestra/commit/6fcfa89c7451650c196df3774b00a1683cd5b7e3))

## [3.21.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.20.0...v3.21.0) (2026-12-14)


### Features

* add archestra_guardrails_settings resource ([#344](https://github.com/archestra-ai/terraform-provider-archestra/issues/344)) ([a5758d7](https://github.com/archestra-ai/terraform-provider-archestra/commit/a5758d7e09a14a761a8046adb6a3cf54438dce1a))

## [3.20.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.19.0...v3.20.0) (2026-12-14)


### Features

* add archestra_built_in_agent resource ([#340](https://github.com/archestra-ai/terraform-provider-archestra/issues/340)) ([ed8c054](https://github.com/archestra-ai/terraform-provider-archestra/commit/ed8c054c5a95034837b5e1dccb89d95bb45046cd))
* **built_in_agent:** add labels ([#343](https://github.com/archestra-ai/terraform-provider-archestra/issues/343)) ([154cfd5](https://github.com/archestra-ai/terraform-provider-archestra/commit/154cfd53fa04df0191a8a8a3877131dbf46a7fc5))
* **organization_settings:** add iac_managed_label ([#342](https://github.com/archestra-ai/terraform-provider-archestra/issues/342)) ([7ed5134](https://github.com/archestra-ai/terraform-provider-archestra/commit/7ed513461abb5ee642909ac95068c611855220bf))


### Bug Fixes

* keep configured secrets on archestra_mcp_registry_entry when the API leaves them out ([#341](https://github.com/archestra-ai/terraform-provider-archestra/issues/341)) ([e5f4dc9](https://github.com/archestra-ai/terraform-provider-archestra/commit/e5f4dc9f439e7f35868f217b38727d037426ea41))
* show why the API refused to delete an archestra_environment; sync platform API to 1.5.0-rc.50 ([#331](https://github.com/archestra-ai/terraform-provider-archestra/issues/331)) ([66ceb1c](https://github.com/archestra-ai/terraform-provider-archestra/commit/66ceb1c9cbfb5abb0ffed93af1ca4699a55fda08))


### Documentation

* move CLAUDE.md to AGENTS.md, remove the v3 migration guide and audit/ ([#336](https://github.com/archestra-ai/terraform-provider-archestra/issues/336)) ([b71e0ee](https://github.com/archestra-ai/terraform-provider-archestra/commit/b71e0ee9382e3bdaf759747141fb220512d6e502))


### Dependencies

* bump the github-actions-dependencies group across 1 directory with 5 updates ([#330](https://github.com/archestra-ai/terraform-provider-archestra/issues/330)) ([125e73b](https://github.com/archestra-ai/terraform-provider-archestra/commit/125e73b2f692aca0d1070716154a4ec2ade02d38))
* bump the github-actions-dependencies group across 1 directory with 5 updates ([#338](https://github.com/archestra-ai/terraform-provider-archestra/issues/338)) ([4c53db7](https://github.com/archestra-ai/terraform-provider-archestra/commit/4c53db77d56742b343f8b8490d026c5e763ff763))
* **terraform:** bump github.com/oapi-codegen/runtime from 1.9.1 to 1.10.0 in the terraform-go-dependencies group ([#337](https://github.com/archestra-ai/terraform-provider-archestra/issues/337)) ([43f0aea](https://github.com/archestra-ai/terraform-provider-archestra/commit/43f0aeaf37510d977c941d0bd2bef11fa9679354))

## [3.19.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.18.0...v3.19.0) (2026-12-05)


### Features

* manage the log archive on archestra_organization_settings ([#328](https://github.com/archestra-ai/terraform-provider-archestra/issues/328)) ([2b8ad85](https://github.com/archestra-ai/terraform-provider-archestra/commit/2b8ad85573daafdd156f7bf35f1c192159a3c23f))


### Bug Fixes

* document decision models from more providers and the decisions output modality; sync platform API to 1.5.0-rc.49 ([#326](https://github.com/archestra-ai/terraform-provider-archestra/issues/326)) ([78cb5fc](https://github.com/archestra-ai/terraform-provider-archestra/commit/78cb5fcb47b60f28e4fa628e233bff8ccdc5a0bf))


### Documentation

* drop the Archestra version gate from archestra_schedule's project_id ([#329](https://github.com/archestra-ai/terraform-provider-archestra/issues/329)) ([858b808](https://github.com/archestra-ai/terraform-provider-archestra/commit/858b80801b6223ca52e76a605e3eeaf957116d48))

## [3.18.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.17.0...v3.18.0) (2026-12-03)


### Features

* accept the usage role permission and require archestra_credential key again; sync platform API to 1.5.0-rc.48 ([#324](https://github.com/archestra-ai/terraform-provider-archestra/issues/324)) ([69c7f14](https://github.com/archestra-ai/terraform-provider-archestra/commit/69c7f147740199fe7c471e97622fc45d6b00a787))

## [3.17.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.16.0...v3.17.0) (2026-12-02)


### Features

* derive archestra_credential keys and deprecate plugin enabled; sync platform API to 1.5.0-rc.47 ([#320](https://github.com/archestra-ai/terraform-provider-archestra/issues/320)) ([ec9e4ff](https://github.com/archestra-ai/terraform-provider-archestra/commit/ec9e4ffb3fffb4bd34df3c3b0b66a1d64a5b4c36))


### Bug Fixes

* **credential:** rename archestra_credential in place instead of replacing it ([#321](https://github.com/archestra-ai/terraform-provider-archestra/issues/321)) ([4ac04d4](https://github.com/archestra-ai/terraform-provider-archestra/commit/4ac04d4133fd6c36cc71a8f3cce99eb174b04954))

## [3.16.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.15.0...v3.16.0) (2026-12-01)


### Features

* add archestra_skill data source to look a skill up by name ([#317](https://github.com/archestra-ai/terraform-provider-archestra/issues/317)) ([d5b333f](https://github.com/archestra-ai/terraform-provider-archestra/commit/d5b333fa981163bf2b97a6abda34c1a35a8cd2a3))

## [3.15.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.14.0...v3.15.0) (2026-11-30)


### Features

* add archestra_agent_runtime_tiers resource ([#315](https://github.com/archestra-ai/terraform-provider-archestra/issues/315)) ([4c5ff21](https://github.com/archestra-ai/terraform-provider-archestra/commit/4c5ff21b43a0723d77164ecd0ae8b7b8f6d90873))

## [3.14.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.13.1...v3.14.0) (2026-11-29)


### Features

* **schedule:** make project_id optional on archestra_schedule ([#312](https://github.com/archestra-ai/terraform-provider-archestra/issues/312)) ([022777d](https://github.com/archestra-ai/terraform-provider-archestra/commit/022777d2015251b354da95c234bff6b4e596bf2d))

## [3.13.1](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.13.0...v3.13.1) (2026-11-28)


### Bug Fixes

* list archestra_tools from the registry's light tool listings ([#310](https://github.com/archestra-ai/terraform-provider-archestra/issues/310)) ([510a48d](https://github.com/archestra-ai/terraform-provider-archestra/commit/510a48d38c07c92f47fb919e45850041abb7e6ff))


### Dependencies

* bump the github-actions-dependencies group across 2 directories with 5 updates ([#308](https://github.com/archestra-ai/terraform-provider-archestra/issues/308)) ([8f08449](https://github.com/archestra-ai/terraform-provider-archestra/commit/8f0844975ffe0a0b778a73d030ae0def568fd5de))
* **terraform:** bump the terraform-go-dependencies group with 3 updates ([#307](https://github.com/archestra-ai/terraform-provider-archestra/issues/307)) ([3ac3427](https://github.com/archestra-ai/terraform-provider-archestra/commit/3ac3427d2c4713f145263b0bae031519d548d00f))

## [3.13.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.12.0...v3.13.0) (2026-11-28)


### Features

* agent load balancing, runtime ports, and tool ID maps from one call ([#305](https://github.com/archestra-ai/terraform-provider-archestra/issues/305)) ([f452d4f](https://github.com/archestra-ai/terraform-provider-archestra/commit/f452d4f53ae9069d83e9455d4e7c69fe5c43d472))
* auto router past-session settings; sync platform API to 1.5.0-rc.46 ([#303](https://github.com/archestra-ai/terraform-provider-archestra/issues/303)) ([39ffbde](https://github.com/archestra-ai/terraform-provider-archestra/commit/39ffbdeb3185a02d1ca6ae4df36a89ca9bebab4e))

## [3.12.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.11.0...v3.12.0) (2026-11-27)


### Features

* sync platform API to 1.5.0-rc.45; add progressive subagent loading and new settings, fix gateway failover drift ([#299](https://github.com/archestra-ai/terraform-provider-archestra/issues/299)) ([7b193c9](https://github.com/archestra-ai/terraform-provider-archestra/commit/7b193c9f51c2a25020a625ec37d162589ba85bc1))

## [3.11.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.10.0...v3.11.0) (2026-11-23)


### Features

* accept guardrailsLog and clientConnection role permissions; sync platform API to 1.5.0-rc.44 ([#297](https://github.com/archestra-ai/terraform-provider-archestra/issues/297)) ([aa46fd1](https://github.com/archestra-ai/terraform-provider-archestra/commit/aa46fd1d13b720180391ad1fd3bfccc90cc29899))
* expose model reasoning effort levels; sync platform API to 1.5.0-rc.42 ([#292](https://github.com/archestra-ai/terraform-provider-archestra/issues/292)) ([0655fdb](https://github.com/archestra-ai/terraform-provider-archestra/commit/0655fdb5929ea66c63db2ab89da221c2fa8a43f4))


### Dependencies

* **terraform:** bump github.com/oapi-codegen/runtime from 1.8.0 to 1.9.0 in the terraform-go-dependencies group ([#290](https://github.com/archestra-ai/terraform-provider-archestra/issues/290)) ([843812f](https://github.com/archestra-ai/terraform-provider-archestra/commit/843812f6f8c32db6d663b19602fca2cbec7588ba))

## [3.10.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.9.1...v3.10.0) (2026-11-21)


### Features

* **crossplane:** use hardened Alpine for provider image ([#286](https://github.com/archestra-ai/terraform-provider-archestra/issues/286)) ([5d3576b](https://github.com/archestra-ai/terraform-provider-archestra/commit/5d3576b9ed9cf08e4aaafc2e6a4e497ad9cd66eb))


### Dependencies

* bump archestra-ai/.github from 1.24.0 to 1.25.2 in the github-actions-dependencies group across 1 directory ([#291](https://github.com/archestra-ai/terraform-provider-archestra/issues/291)) ([653b9b9](https://github.com/archestra-ai/terraform-provider-archestra/commit/653b9b99c18664a2e76db3d075bf2d12b0e252c8))

## [3.9.1](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.9.0...v3.9.1) (2026-11-21)


### Bug Fixes

* **crossplane:** build the provider image with COPY and a checksum-verified OpenTofu ([#283](https://github.com/archestra-ai/terraform-provider-archestra/issues/283)) ([940f321](https://github.com/archestra-ai/terraform-provider-archestra/commit/940f321f2163069886d9d1ac20a5de97c87eeb9d))
* **release:** run the release publisher's fixed malware scan ([#281](https://github.com/archestra-ai/terraform-provider-archestra/issues/281)) ([cf4e037](https://github.com/archestra-ai/terraform-provider-archestra/commit/cf4e037717e5387a9ddf99789ea456ad02f58d1c))

## [3.9.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.8.0...v3.9.0) (2026-11-20)


### Features

* MCP runtime tiers, OAuth client federated credentials and pool routing strategy; sync platform API to 1.5.0-rc.41 ([#278](https://github.com/archestra-ai/terraform-provider-archestra/issues/278)) ([af3631c](https://github.com/archestra-ai/terraform-provider-archestra/commit/af3631ca54de536037397f170e6eb42cf9b7bcff))


### Bug Fixes

* **crossplane:** run OpenTofu 1.13.9 instead of Terraform 1.5.7 ([#277](https://github.com/archestra-ai/terraform-provider-archestra/issues/277)) ([50f6110](https://github.com/archestra-ai/terraform-provider-archestra/commit/50f61100b4c79654e48d22a53486824f456357ff))

## [3.8.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.7.0...v3.8.0) (2026-11-20)


### Features

* name teams, service accounts, keys and pools by reference in sharing grants and limits ([#276](https://github.com/archestra-ai/terraform-provider-archestra/issues/276)) ([b819ac4](https://github.com/archestra-ai/terraform-provider-archestra/commit/b819ac495db84dd62789a604d4769f61bc8836d0))
* sign in with workload identity in the Terraform and Crossplane providers ([#273](https://github.com/archestra-ai/terraform-provider-archestra/issues/273)) ([72ef5b7](https://github.com/archestra-ai/terraform-provider-archestra/commit/72ef5b7ff697826b062a5be6bbe55ceb97ee13ba))
* site notification, guardrails policy and ChatOps resources (incl. per-agent Slack bots), plus six lookup data sources ([#274](https://github.com/archestra-ai/terraform-provider-archestra/issues/274)) ([1fd68ff](https://github.com/archestra-ai/terraform-provider-archestra/commit/1fd68ff37478f9097b82a105ca5084999be3ab90))

## [3.7.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.6.0...v3.7.0) (2026-11-20)


### Features

* service account descriptions; sync platform API to 1.5.0-rc.40 ([#264](https://github.com/archestra-ai/terraform-provider-archestra/issues/264)) ([dab860a](https://github.com/archestra-ai/terraform-provider-archestra/commit/dab860a8f3ccf11096e832e36b45fa8529379488))


### Bug Fixes

* **deps:** build with Go 1.26.11 and golang.org/x/net v0.62.0 ([#272](https://github.com/archestra-ai/terraform-provider-archestra/issues/272)) ([ab7747a](https://github.com/archestra-ai/terraform-provider-archestra/commit/ab7747a8dd617f7d0f57ec16a42b4c7c366321a9))

## [3.6.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.5.0...v3.6.0) (2026-11-17)


### Features

* look up an installed MCP server with a data source ([#261](https://github.com/archestra-ai/terraform-provider-archestra/issues/261)) ([ce8c6da](https://github.com/archestra-ai/terraform-provider-archestra/commit/ce8c6dadbb357af1d59ec98d58553d07da173251))

## [3.5.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.4.0...v3.5.0) (2026-11-17)


### Features

* look up existing objects by name with data sources ([#259](https://github.com/archestra-ai/terraform-provider-archestra/issues/259)) ([26c2aac](https://github.com/archestra-ai/terraform-provider-archestra/commit/26c2aac23d34fbb9c0b85e76464f5f24828e8d64))
* per-kind deploy grants on environments; sync platform API to 1.5.0-rc.37 ([#258](https://github.com/archestra-ai/terraform-provider-archestra/issues/258)) ([712414b](https://github.com/archestra-ai/terraform-provider-archestra/commit/712414ba2502305e50845beabc3d7ccf75ddb37c))

## [3.4.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.3.0...v3.4.0) (2026-11-16)


### Features

* manage service account federated credentials ([#256](https://github.com/archestra-ai/terraform-provider-archestra/issues/256)) ([24c61fe](https://github.com/archestra-ai/terraform-provider-archestra/commit/24c61fe8e5e0adfd8c0329514a00d826797c2c96))

## [3.3.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.2.1...v3.3.0) (2026-11-16)


### Features

* AWS IAM sign-in and tool prefix on MCP registry entries; sync platform API to 1.5.0-rc.35 ([#250](https://github.com/archestra-ai/terraform-provider-archestra/issues/250)) ([57f3a1f](https://github.com/archestra-ai/terraform-provider-archestra/commit/57f3a1fd0a9115600248ae3c9cb40b8fa5ed627b))
* identity_bindings on agents and gateways, replacing entra_agent_identity_id ([#254](https://github.com/archestra-ai/terraform-provider-archestra/issues/254)) ([efda526](https://github.com/archestra-ai/terraform-provider-archestra/commit/efda526d4e8cc1d68c512ce33a44b01f3d8aa2ef))

## [3.2.1](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.2.0...v3.2.1) (2026-11-15)


### Dependencies

* bump the github-actions-dependencies group across 1 directory with 2 updates ([#246](https://github.com/archestra-ai/terraform-provider-archestra/issues/246)) ([69373f5](https://github.com/archestra-ai/terraform-provider-archestra/commit/69373f5fc7a1e20b694bc5eebf1624cfce90946d))

## [3.2.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.1.5...v3.2.0) (2026-11-14)


### Features

* manage blob providers, cost exports, knowledge connectors, auto routers and battery installs ([#243](https://github.com/archestra-ai/terraform-provider-archestra/issues/243)) ([35c7e33](https://github.com/archestra-ai/terraform-provider-archestra/commit/35c7e33e59fa9b0e79f9049d90fc7858f81dd4fa))

## [3.1.5](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.1.4...v3.1.5) (2026-11-13)


### Bug Fixes

* align provider with platform rc.32 contracts ([#222](https://github.com/archestra-ai/terraform-provider-archestra/issues/222)) ([319faa9](https://github.com/archestra-ai/terraform-provider-archestra/commit/319faa930975d60a6bab798b0841474a8a6f3893))

## [3.1.4](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.1.3...v3.1.4) (2026-11-08)


### Bug Fixes

* **release:** pin the rotated provider signing key ([#237](https://github.com/archestra-ai/terraform-provider-archestra/issues/237)) ([61b284f](https://github.com/archestra-ai/terraform-provider-archestra/commit/61b284f37df081650ca504a07be72443221e3260))

## [3.1.3](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.1.2...v3.1.3) (2026-11-07)


### Bug Fixes

* align provider with platform rc.19 contracts ([#220](https://github.com/archestra-ai/terraform-provider-archestra/issues/220)) ([a9d6d57](https://github.com/archestra-ai/terraform-provider-archestra/commit/a9d6d576310a8619120a6bc296d7d0c41743ccdf))


### Dependencies

* bump kin-openapi, oapi-codegen, grpc and x/crypto for security alerts ([#232](https://github.com/archestra-ai/terraform-provider-archestra/issues/232)) ([a997187](https://github.com/archestra-ai/terraform-provider-archestra/commit/a997187ab8bd946fa43c4f3bdf67062ab50f3145))
* bump the github-actions-dependencies group across 1 directory with 2 updates ([#225](https://github.com/archestra-ai/terraform-provider-archestra/issues/225)) ([dcc1730](https://github.com/archestra-ai/terraform-provider-archestra/commit/dcc1730b500a137e05fd72353ad1f884d59bc615))
* **terraform:** bump github.com/oapi-codegen/runtime from 1.7.0 to 1.8.0 in the terraform-go-dependencies group across 1 directory ([#218](https://github.com/archestra-ai/terraform-provider-archestra/issues/218)) ([f8eaa3d](https://github.com/archestra-ai/terraform-provider-archestra/commit/f8eaa3de29f45995fe05296279e72518bca0ee5e))
* **terraform:** bump google.golang.org/grpc from 1.79.3 to 1.83.2 ([#231](https://github.com/archestra-ai/terraform-provider-archestra/issues/231)) ([0eed74a](https://github.com/archestra-ai/terraform-provider-archestra/commit/0eed74a39b7736a5a5b986b27f25963c7534bfb5))

## [3.1.2](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.1.1...v3.1.2) (2026-10-30)


### Bug Fixes

* identify model pool OpenAPI preflight failures ([#216](https://github.com/archestra-ai/terraform-provider-archestra/issues/216)) ([64a418b](https://github.com/archestra-ai/terraform-provider-archestra/commit/64a418b43e1cfc8d155c22c547113889170c1adf))

## [3.1.1](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.1.0...v3.1.1) (2026-10-30)


### Bug Fixes

* **crossplane:** resolve managed resource relationships consistently ([#214](https://github.com/archestra-ai/terraform-provider-archestra/issues/214)) ([b246520](https://github.com/archestra-ai/terraform-provider-archestra/commit/b246520f00d42d7d3b623081748afd269f3a8a1e))

## [3.1.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.0.4...v3.1.0) (2026-10-28)


### Features

* manage model pools with Terraform and Crossplane ([#212](https://github.com/archestra-ai/terraform-provider-archestra/issues/212)) ([7541220](https://github.com/archestra-ai/terraform-provider-archestra/commit/75412204125b5f212f51d82a788431d22b337f71))

## [3.0.4](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.0.3...v3.0.4) (2026-10-28)


### Bug Fixes

* render and verify the public Marketplace logo ([#207](https://github.com/archestra-ai/terraform-provider-archestra/issues/207)) ([eb237fd](https://github.com/archestra-ai/terraform-provider-archestra/commit/eb237fd3261162f5e876eae47b7e1be01c390d9a))
* synchronize platform API client ([#205](https://github.com/archestra-ai/terraform-provider-archestra/issues/205)) ([9201766](https://github.com/archestra-ai/terraform-provider-archestra/commit/920176622150774260c52c6753e3ccec3fde0607))


### Documentation

* improve Crossplane setup and Marketplace resource documentation ([#210](https://github.com/archestra-ai/terraform-provider-archestra/issues/210)) ([13b7d8c](https://github.com/archestra-ai/terraform-provider-archestra/commit/13b7d8c6dc91ed97503f489dd1003278386357e0))


### Code Refactoring

* **vault:** remove read-only secret references ([#209](https://github.com/archestra-ai/terraform-provider-archestra/issues/209)) ([732e0a8](https://github.com/archestra-ai/terraform-provider-archestra/commit/732e0a8246d8d3f224b7bb7f672d5c92a63eb564))

## [3.0.3](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.0.2...v3.0.3) (2026-10-24)


### Bug Fixes

* **ci:** include Marketplace logo and listing in Crossplane releases ([#203](https://github.com/archestra-ai/terraform-provider-archestra/issues/203)) ([2252725](https://github.com/archestra-ai/terraform-provider-archestra/commit/225272532d79fa7366a4ebf9bb7f1122a327f705))

## [3.0.2](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.0.1...v3.0.2) (2026-10-24)


### Dependencies

* bump the github-actions-dependencies group across 3 directories with 12 updates ([#201](https://github.com/archestra-ai/terraform-provider-archestra/issues/201)) ([671a76e](https://github.com/archestra-ai/terraform-provider-archestra/commit/671a76e021d48e75fe4af60d8ad9be9e70c0dab6))
* **terraform:** bump golang.org/x/tools from 0.43.0 to 0.52.0 in the terraform-go-dependencies group ([#200](https://github.com/archestra-ai/terraform-provider-archestra/issues/200)) ([2eab2c6](https://github.com/archestra-ai/terraform-provider-archestra/commit/2eab2c683769632e550867c522d91be142dac438))


### Code Refactoring

* **ci:** use shared organization authentication actions ([#198](https://github.com/archestra-ai/terraform-provider-archestra/issues/198)) ([2a6a603](https://github.com/archestra-ai/terraform-provider-archestra/commit/2a6a6039edd7f8816c025290b29d1b2121ace4a5))

## [3.0.1](https://github.com/archestra-ai/terraform-provider-archestra/compare/v3.0.0...v3.0.1) (2026-10-22)


### Bug Fixes

* **examples:** make the published examples apply on 3.0.0 and validate them in CI ([#196](https://github.com/archestra-ai/terraform-provider-archestra/issues/196)) ([1a00a30](https://github.com/archestra-ai/terraform-provider-archestra/commit/1a00a30a931eb1cdce9d8ab574280e64c453ccad))

## [3.0.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v2.4.1...v3.0.0) (2026-10-22)


### ⚠ BREAKING CHANGES

* add platform-version.txt and stop sending retired request fields ([#184](https://github.com/archestra-ai/terraform-provider-archestra/issues/184))
* consolidate provider resources and modernize both Crossplane scopes ([#180](https://github.com/archestra-ai/terraform-provider-archestra/issues/180))

### Features

* add platform-version.txt and stop sending retired request fields ([#184](https://github.com/archestra-ai/terraform-provider-archestra/issues/184)) ([11e785b](https://github.com/archestra-ai/terraform-provider-archestra/commit/11e785b2d5384f78a08fff43854b6e6559828020))
* consolidate provider resources and modernize both Crossplane scopes ([#180](https://github.com/archestra-ai/terraform-provider-archestra/issues/180)) ([bf083ca](https://github.com/archestra-ai/terraform-provider-archestra/commit/bf083ca596587ccf8565c78017b7e56ab928f233))


### Bug Fixes

* **ci:** validate Crossplane coverage badges without pushing to main ([#189](https://github.com/archestra-ai/terraform-provider-archestra/issues/189)) ([bf68e86](https://github.com/archestra-ai/terraform-provider-archestra/commit/bf68e86b3718cffbf33168368c1e855a5cb4f3e6))
* disable Archestra telemetry in CI ([#182](https://github.com/archestra-ai/terraform-provider-archestra/issues/182)) ([8c76a03](https://github.com/archestra-ai/terraform-provider-archestra/commit/8c76a03602e260a4b512e2269313ee5ef57cc4ba))
* keep only API inputs and the credential in the virtual key schema ([#191](https://github.com/archestra-ai/terraform-provider-archestra/issues/191)) ([c937a0c](https://github.com/archestra-ai/terraform-provider-archestra/commit/c937a0c9882704760ee006a53e79b330bc893b56))


### Documentation

* correct the 3.0.0 release and compatibility notes ([#190](https://github.com/archestra-ai/terraform-provider-archestra/issues/190)) ([83479ba](https://github.com/archestra-ai/terraform-provider-archestra/commit/83479ba3404d208c2512dd2013ede8496694b6f6))
* make the Vault-vended key example work for service accounts ([#185](https://github.com/archestra-ai/terraform-provider-archestra/issues/185)) ([aff1cee](https://github.com/archestra-ai/terraform-provider-archestra/commit/aff1ceeb895ae5e66f95f7750bee6cce625fe203))

## [2.4.1](https://github.com/archestra-ai/terraform-provider-archestra/compare/v2.4.0...v2.4.1) (2026-10-16)


### Bug Fixes

* bundle matching Terraform release in Crossplane packages ([#177](https://github.com/archestra-ai/terraform-provider-archestra/issues/177)) ([1bfa6de](https://github.com/archestra-ai/terraform-provider-archestra/commit/1bfa6def6404de255b54c9729ba9ac604284fd8f))
* **ci:** use a published credential acceptance image and matching client ([#179](https://github.com/archestra-ai/terraform-provider-archestra/issues/179)) ([4709b57](https://github.com/archestra-ai/terraform-provider-archestra/commit/4709b5714c73e3521c312f721789dcc764856506))

## [2.4.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v2.3.1...v2.4.0) (2026-09-14)


### Features

* manage shared GitHub App user credentials ([#175](https://github.com/archestra-ai/terraform-provider-archestra/issues/175)) ([eb89448](https://github.com/archestra-ai/terraform-provider-archestra/commit/eb8944846a3df92d5845ccea099017fce62b5b34))

## [2.3.1](https://github.com/archestra-ai/terraform-provider-archestra/compare/v2.3.0...v2.3.1) (2026-09-13)


### Bug Fixes

* allow unknown runtime settings during agent validation ([#172](https://github.com/archestra-ai/terraform-provider-archestra/issues/172)) ([ef21250](https://github.com/archestra-ai/terraform-provider-archestra/commit/ef2125030bf088099cfcbe66d3f8e123f15220fc))
* use pinned goimports in Crossplane releases ([#173](https://github.com/archestra-ai/terraform-provider-archestra/issues/173)) ([2706dcc](https://github.com/archestra-ai/terraform-provider-archestra/commit/2706dcc48562c327030c9110fa02c11ca28e208a))

## [2.3.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v2.2.1...v2.3.0) (2026-09-13)


### Features

* **agent:** manage native Claude runtime authentication ([#170](https://github.com/archestra-ai/terraform-provider-archestra/issues/170)) ([cfede50](https://github.com/archestra-ai/terraform-provider-archestra/commit/cfede50778ff3817cff1d791f499e83aa51e6e22))

## [2.2.1](https://github.com/archestra-ai/terraform-provider-archestra/compare/v2.2.0...v2.2.1) (2026-09-03)


### Bug Fixes

* **tool:** support paginated tool lookup ([#168](https://github.com/archestra-ai/terraform-provider-archestra/issues/168)) ([1ba7d8f](https://github.com/archestra-ai/terraform-provider-archestra/commit/1ba7d8f8d8e2afb4618ee68370cbf13bc4b51bb6))

## [2.2.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v2.1.1...v2.2.0) (2026-09-03)


### Features

* **agent:** rename background execution to runtime ([#166](https://github.com/archestra-ai/terraform-provider-archestra/issues/166)) ([e1488c5](https://github.com/archestra-ai/terraform-provider-archestra/commit/e1488c5182f89bd9a7a92688f89bf96e97e1d988))

## [2.1.1](https://github.com/archestra-ai/terraform-provider-archestra/compare/v2.1.0...v2.1.1) (2026-09-01)


### Bug Fixes

* **agent:** tolerate unknown background_execution environment/credentials lists ([#164](https://github.com/archestra-ai/terraform-provider-archestra/issues/164)) ([2a7a1e2](https://github.com/archestra-ai/terraform-provider-archestra/commit/2a7a1e2fea4b1d5e34e4209ca8e37c42b6046ec0))

## [2.1.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v2.0.0...v2.1.0) (2026-09-01)


### Features

* agent background_execution, execution credentials, and tool exclusions ([#163](https://github.com/archestra-ai/terraform-provider-archestra/issues/163)) ([8c50ba4](https://github.com/archestra-ai/terraform-provider-archestra/commit/8c50ba472daf2e7fd3e177c51ebd24899c5ebd43))


### Dependencies

* **terraform:** bump github.com/oapi-codegen/runtime from 1.6.0 to 1.7.0 in the terraform-go-dependencies group across 1 directory ([#159](https://github.com/archestra-ai/terraform-provider-archestra/issues/159)) ([11482a2](https://github.com/archestra-ai/terraform-provider-archestra/commit/11482a212ce6f0397b5700501d7f15d378758c95))

## [2.0.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v1.5.0...v2.0.0) (2026-08-27)


### ⚠ BREAKING CHANGES

* remove archestra_llm_proxy ([#160](https://github.com/archestra-ai/terraform-provider-archestra/issues/160))

### Features

* remove archestra_llm_proxy ([#160](https://github.com/archestra-ai/terraform-provider-archestra/issues/160)) ([a716c8a](https://github.com/archestra-ai/terraform-provider-archestra/commit/a716c8ac71ee9d2107c7d322753bab1dd598435c))

## [1.5.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v1.4.0...v1.5.0) (2026-08-20)


### Features

* scope on archestra_mcp_server_installation ([#157](https://github.com/archestra-ai/terraform-provider-archestra/issues/157)) ([771a6f3](https://github.com/archestra-ai/terraform-provider-archestra/commit/771a6f338e1bb533886dbf4dc30b9ecaa5fdeb59))

## [1.4.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v1.3.0...v1.4.0) (2026-08-15)


### Features

* tool_exposure_mode on archestra_mcp_gateway ([#155](https://github.com/archestra-ai/terraform-provider-archestra/issues/155)) ([eb4f512](https://github.com/archestra-ai/terraform-provider-archestra/commit/eb4f512156dec31eb9dbb9871285605cd1740570))

## [1.3.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v1.2.0...v1.3.0) (2026-08-13)


### Features

* archestra_agent_delegation resource ([#154](https://github.com/archestra-ai/terraform-provider-archestra/issues/154)) ([aa21a0c](https://github.com/archestra-ai/terraform-provider-archestra/commit/aa21a0c54a18303c8457dc82f4738321912ed3e5))


### Dependencies

* **terraform:** bump github.com/hashicorp/terraform-plugin-sdk/v2 from 2.40.0 to 2.40.1 in the terraform-go-dependencies group across 1 directory ([#91](https://github.com/archestra-ai/terraform-provider-archestra/issues/91)) ([7c076e6](https://github.com/archestra-ai/terraform-provider-archestra/commit/7c076e67eb67f289b7d5b514e97ccd177d5f4f0a))
* **terraform:** bump github.com/oapi-codegen/runtime from 1.4.0 to 1.4.1 in the terraform-go-dependencies group ([#151](https://github.com/archestra-ai/terraform-provider-archestra/issues/151)) ([4bb658e](https://github.com/archestra-ai/terraform-provider-archestra/commit/4bb658ed1d579c11c99b9dcaede08804eef68907))
* **terraform:** bump the terraform-go-dependencies group across 1 directory with 2 updates ([#153](https://github.com/archestra-ai/terraform-provider-archestra/issues/153)) ([4879d5a](https://github.com/archestra-ai/terraform-provider-archestra/commit/4879d5aac7738ab9b9cd9f91d563c2de18944ede))

## [1.2.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v1.1.4...v1.2.0) (2026-05-22)


### Features

* **ci:** add Crossplane coverage report + README badge ([#143](https://github.com/archestra-ai/terraform-provider-archestra/issues/143)) ([c2fa4df](https://github.com/archestra-ai/terraform-provider-archestra/commit/c2fa4df840812266d85df476bc96964fe39ab89b))


### Bug Fixes

* **provider:** treat empty ID in Read as "not yet created" ([#147](https://github.com/archestra-ai/terraform-provider-archestra/issues/147)) ([1a05b82](https://github.com/archestra-ai/terraform-provider-archestra/commit/1a05b824c7abba1b75551b587f5f18929b077bcd))


### Documentation

* add Crossplane MR quickstart to README step 5 ([#149](https://github.com/archestra-ai/terraform-provider-archestra/issues/149)) ([2faf041](https://github.com/archestra-ai/terraform-provider-archestra/commit/2faf0419b487e8a39371caac4e7df13f6448bbba))
* add Crossplane section + tighten Releases explanation ([#145](https://github.com/archestra-ai/terraform-provider-archestra/issues/145)) ([7f1fdba](https://github.com/archestra-ai/terraform-provider-archestra/commit/7f1fdba5c09e914a93007da0ee849a4038ce4e2c))
* add Resource coverage table to README ([#148](https://github.com/archestra-ai/terraform-provider-archestra/issues/148)) ([d2d28b1](https://github.com/archestra-ai/terraform-provider-archestra/commit/d2d28b1b7a1f3cbf22b4ab92d3bd23b6fdc6958f))

## [1.1.4](https://github.com/archestra-ai/terraform-provider-archestra/compare/v1.1.3...v1.1.4) (2026-05-22)


### Bug Fixes

* **ci:** build both linux archs before pushing the xpkg ([#141](https://github.com/archestra-ai/terraform-provider-archestra/issues/141)) ([2271b98](https://github.com/archestra-ai/terraform-provider-archestra/commit/2271b98d58f86ff4b0ebfc8f51030b3a0874e5d1))

## [1.1.3](https://github.com/archestra-ai/terraform-provider-archestra/compare/v1.1.2...v1.1.3) (2026-05-22)


### Bug Fixes

* **ci:** read release-please outputs without .-- namespace prefix ([#139](https://github.com/archestra-ai/terraform-provider-archestra/issues/139)) ([29afd33](https://github.com/archestra-ai/terraform-provider-archestra/commit/29afd3317a8df25de752dd90c730d979b25a76d4))

## [1.1.2](https://github.com/archestra-ai/terraform-provider-archestra/compare/v1.1.1...v1.1.2) (2026-05-22)


### Bug Fixes

* **ci:** remove trailing comma from release-please manifest ([#137](https://github.com/archestra-ai/terraform-provider-archestra/issues/137)) ([7b13089](https://github.com/archestra-ai/terraform-provider-archestra/commit/7b13089ae23b78bb366d138b5e2d6e4490d201c8))

## [1.1.1](https://github.com/archestra-ai/terraform-provider-archestra/compare/v1.1.0...v1.1.1) (2026-05-22)


### Bug Fixes

* **ci:** authenticate to Upbound via docker login, not up login ([#131](https://github.com/archestra-ai/terraform-provider-archestra/issues/131)) ([7c27a46](https://github.com/archestra-ai/terraform-provider-archestra/commit/7c27a469789a34ffc7eabb4da51eb0d2f07e9ec7))
* **crossplane:** point install example at the real registry ([#133](https://github.com/archestra-ai/terraform-provider-archestra/issues/133)) ([b023c57](https://github.com/archestra-ai/terraform-provider-archestra/commit/b023c570f24af2896f75adf71e2c20fb47c87422))

## [1.1.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v1.0.0...v1.1.0) (2026-05-22)


### Features

* **crossplane:** seed initial release at v1.0.0 ([#129](https://github.com/archestra-ai/terraform-provider-archestra/issues/129)) ([e31468e](https://github.com/archestra-ai/terraform-provider-archestra/commit/e31468e50ecd6971b5ddeff418d885d081ad78e7))


### Bug Fixes

* **ci:** restore missing comma in release-please manifest ([#127](https://github.com/archestra-ai/terraform-provider-archestra/issues/127)) ([8ee2d5b](https://github.com/archestra-ai/terraform-provider-archestra/commit/8ee2d5b7def968d4f071756232fa83ad06874d37))

## [1.0.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v0.6.0...v1.0.0) (2026-05-06)


### ⚠ BREAKING CHANGES

* merge-patch architecture, 11 bug fixes, UX hardening (v1.2.20) ([#87](https://github.com/archestra-ai/terraform-provider-archestra/issues/87))

### Features

* merge-patch architecture, 11 bug fixes, UX hardening (v1.2.20) ([#87](https://github.com/archestra-ai/terraform-provider-archestra/issues/87)) ([a263c9c](https://github.com/archestra-ai/terraform-provider-archestra/commit/a263c9cfe08cb34e06e618e08c8e28f684cb534b))


### Bug Fixes

* **test:** silence staticcheck SA5011 after t.Fatal nil-check ([#90](https://github.com/archestra-ai/terraform-provider-archestra/issues/90)) ([272017c](https://github.com/archestra-ai/terraform-provider-archestra/commit/272017cea2d2e2e8e2632c96c81308473e9da005))


### Dependencies

* **terraform:** bump the terraform-go-dependencies group across 1 directory with 2 updates ([#89](https://github.com/archestra-ai/terraform-provider-archestra/issues/89)) ([7e5d841](https://github.com/archestra-ai/terraform-provider-archestra/commit/7e5d841508cc11ba3512556d568d0df202afe91e))
* **terraform:** bump the terraform-go-dependencies group across 1 directory with 5 updates ([#80](https://github.com/archestra-ai/terraform-provider-archestra/issues/80)) ([39f2051](https://github.com/archestra-ai/terraform-provider-archestra/commit/39f205199e902d8288ab7e45f067989b0676d7ea))

## [0.6.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v0.5.0...v0.6.0) (2026-04-23)


### Features

* update provider for Archestra v1.2.20 API ([#82](https://github.com/archestra-ai/terraform-provider-archestra/issues/82)) ([f658cd4](https://github.com/archestra-ai/terraform-provider-archestra/commit/f658cd45f4a9e96a07607b387718cf019635b3f0))


### Dependencies

* **terraform:** bump github.com/hashicorp/terraform-plugin-sdk/v2 from 2.38.1 to 2.38.2 in the terraform-go-dependencies group ([#77](https://github.com/archestra-ai/terraform-provider-archestra/issues/77)) ([cc21eec](https://github.com/archestra-ai/terraform-provider-archestra/commit/cc21eec3cc4141d8de5ca1390ecbbed3a5371c91))

## [0.5.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v0.4.1...v0.5.0) (2026-01-06)


### Features

* add `archestra_prompt` resource + data sources ([#67](https://github.com/archestra-ai/terraform-provider-archestra/issues/67)) ([8b1f024](https://github.com/archestra-ai/terraform-provider-archestra/commit/8b1f024a286f9bfe22b3633d747c2f33f99188ca))
* add `archestra_sso_provider` resource ([#65](https://github.com/archestra-ai/terraform-provider-archestra/issues/65)) ([37bf7ac](https://github.com/archestra-ai/terraform-provider-archestra/commit/37bf7ac08c90f9dc33bb4be8f17ad3b4bde956e6))

## [0.4.1](https://github.com/archestra-ai/terraform-provider-archestra/compare/v0.4.0...v0.4.1) (2025-12-29)


### Bug Fixes

* address `docker_image` without `command` + env var bugs in `archestra_mcp_registry_catalog_item` resource ([#62](https://github.com/archestra-ai/terraform-provider-archestra/issues/62)) ([4f5c02b](https://github.com/archestra-ai/terraform-provider-archestra/commit/4f5c02be8590af3915cd48d11b7bef995d6fe470))

## [0.4.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v0.3.0...v0.4.0) (2025-12-29)


### Features

* Add `remote_config` support to `archestra_mcp_registry_catalog_item` resource ([#60](https://github.com/archestra-ai/terraform-provider-archestra/issues/60)) ([836cb78](https://github.com/archestra-ai/terraform-provider-archestra/commit/836cb78d14c1917f00ca944e05a0e46c85576174))

## [0.3.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v0.2.0...v0.3.0) (2025-12-19)


### Features

* add `archestra_dual_llm_config` resource ([#50](https://github.com/archestra-ai/terraform-provider-archestra/issues/50)) ([9e55ec8](https://github.com/archestra-ai/terraform-provider-archestra/commit/9e55ec860fde2cd4dd14f0d4582d0a30290bb2b6))
* add `archestra_profile_tool` resource + rename `archestra_agent_tool` datasource -&gt; `archestra_profile_tool` ([#47](https://github.com/archestra-ai/terraform-provider-archestra/issues/47)) ([e2345ec](https://github.com/archestra-ai/terraform-provider-archestra/commit/e2345ec0436ae2b12159bb3aba907c55cb687a7d))
* after mcp server installation, wait for tools to be available ([#54](https://github.com/archestra-ai/terraform-provider-archestra/issues/54)) ([2b69232](https://github.com/archestra-ai/terraform-provider-archestra/commit/2b6923253b1bd07c7b7e099856f929e5ac2d1262))
* rename `archestra_mcp_server` resource to `archestra_mcp_registry_catalog_item` ([#46](https://github.com/archestra-ai/terraform-provider-archestra/issues/46)) ([baf01b6](https://github.com/archestra-ai/terraform-provider-archestra/commit/baf01b64bd1b8018379e0d54428f8451aafeb0e7))

## [0.2.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v0.1.0...v0.2.0) (2025-12-17)


### Features

* add `archestra_chat_llm_provider_api_key` resource ([#43](https://github.com/archestra-ai/terraform-provider-archestra/issues/43)) ([cefcfca](https://github.com/archestra-ai/terraform-provider-archestra/commit/cefcfcae3c7ae4e9fcb37cdc8159c6d9c2608776))

## [0.1.0](https://github.com/archestra-ai/terraform-provider-archestra/compare/v0.0.5...v0.1.0) (2025-12-17)


### Features

* add `archestra_mcp_server` Resource ([#15](https://github.com/archestra-ai/terraform-provider-archestra/issues/15)) ([8528aba](https://github.com/archestra-ai/terraform-provider-archestra/commit/8528aba32a1f5bf207204f2fad37fe860a591c10))
* add `archestra_organization_settings` resource ([#37](https://github.com/archestra-ai/terraform-provider-archestra/issues/37)) ([d54e0ac](https://github.com/archestra-ai/terraform-provider-archestra/commit/d54e0ac50e207aeac9a935b7b087f0f94b9bff74))
* add `archestra_team_external_group` resource and `archestra_team_external_groups` data source ([#34](https://github.com/archestra-ai/terraform-provider-archestra/issues/34)) ([aa7b286](https://github.com/archestra-ai/terraform-provider-archestra/commit/aa7b2861179bdff8bf1e39ff9fb52731989dd2a5))
* Add cost-saving resources for token pricing, limits, and optimization ([#22](https://github.com/archestra-ai/terraform-provider-archestra/issues/22)) ([8129190](https://github.com/archestra-ai/terraform-provider-archestra/commit/81291907126fdfdc163a91f2821976cf84a078aa))


### Bug Fixes

* add retry mechanism for async tool assignment in agent_tool data source ([#33](https://github.com/archestra-ai/terraform-provider-archestra/issues/33)) ([b41c866](https://github.com/archestra-ai/terraform-provider-archestra/commit/b41c866aeef0bbd62b7120be63c155f48338527a))


### Dependencies

* **terraform:** bump the terraform-go-dependencies group with 2 updates ([#24](https://github.com/archestra-ai/terraform-provider-archestra/issues/24)) ([a9c3e85](https://github.com/archestra-ai/terraform-provider-archestra/commit/a9c3e8556e0335e6a297f8f01580d21e9827cfcd))

## [0.0.5](https://github.com/archestra-ai/terraform-provider-archestra/compare/v0.0.4...v0.0.5) (2025-11-01)


### Features

* add `labels` to `archestra_agent` resource ([#12](https://github.com/archestra-ai/terraform-provider-archestra/issues/12)) ([acf2847](https://github.com/archestra-ai/terraform-provider-archestra/commit/acf28476cfbee55cdae551383c60bc4ec9de972e))

## [0.0.4](https://github.com/archestra-ai/terraform-provider-archestra/compare/v0.0.3...v0.0.4) (2025-10-27)


### Documentation

* remove `is_demo` and `is_default` from `archestra_agent` example ([147a05e](https://github.com/archestra-ai/terraform-provider-archestra/commit/147a05eb123f36c0f989ba44629dc08b1f1d6202))

## [0.0.3](https://github.com/archestra-ai/terraform-provider-archestra/compare/v0.0.2...v0.0.3) (2025-10-27)


### Documentation

* improve/clarify resource argument documentation + remove `is_default` + `is_demo` from agent resource ([#9](https://github.com/archestra-ai/terraform-provider-archestra/issues/9)) ([16fa690](https://github.com/archestra-ai/terraform-provider-archestra/commit/16fa69009ea967376a2a14c2b6dc51dcc3dcec41))

## [0.0.2](https://github.com/archestra-ai/terraform-provider-archestra/compare/v0.0.1...v0.0.2) (2025-10-27)


### Bug Fixes

* outstanding provider issues ([#7](https://github.com/archestra-ai/terraform-provider-archestra/issues/7)) ([c33e1ec](https://github.com/archestra-ai/terraform-provider-archestra/commit/c33e1ec1160976dce6434a4866594c066e9d0162))

## 0.0.1 (2025-10-26)


### Features

* Archestra Terraform provider (hello world) ([#1](https://github.com/archestra-ai/terraform-provider-archestra/issues/1)) ([e1ff1e4](https://github.com/archestra-ai/terraform-provider-archestra/commit/e1ff1e482d93bfa4562c0eeb2bcc5d311fe09fae))
