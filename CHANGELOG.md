## [1.97.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.96.1...v1.97.0) (2026-12-08)

### ✨ Features

* **aws:** assume a role and read shared config files ([#602](https://github.com/ippontech/terraform-provider-anthropic/issues/602)) ([454bbf1](https://github.com/ippontech/terraform-provider-anthropic/commit/454bbf1d47685a1ed4883d94909d387e5e74d840)), closes [#601](https://github.com/ippontech/terraform-provider-anthropic/issues/601)

### 🐛 Bug Fixes

* **deps:** update go dependencies ([#568](https://github.com/ippontech/terraform-provider-anthropic/issues/568)) ([d161883](https://github.com/ippontech/terraform-provider-anthropic/commit/d1618838ddf940aba4367ea71654c2719628566a))
* **skill:** refuse symbolic links and special files in a skill bundle upload ([#615](https://github.com/ippontech/terraform-provider-anthropic/issues/615)) ([2ffd4e2](https://github.com/ippontech/terraform-provider-anthropic/commit/2ffd4e28e2dc8459327699df5852b590b5f65ae8))

### 📚 Documentation

* bind GitLab CI federation rules to immutable project and namespace IDs ([#621](https://github.com/ippontech/terraform-provider-anthropic/issues/621)) ([81e52a4](https://github.com/ippontech/terraform-provider-anthropic/commit/81e52a4ec7ca3f8c9bb3aefe544194c006712218))

## [1.96.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.96.0...v1.96.1) (2026-12-07)

### 🐛 Bug Fixes

* **agent:** restore multiagent reference versions pinned outside Terraform ([#619](https://github.com/ippontech/terraform-provider-anthropic/issues/619)) ([d073a9f](https://github.com/ippontech/terraform-provider-anthropic/commit/d073a9fff9dc4b4cf5b0c66a04ef55374608cbd3))
* **deployment:** pass repository tokens through a write-only attribute ([#595](https://github.com/ippontech/terraform-provider-anthropic/issues/595)) ([d732379](https://github.com/ippontech/terraform-provider-anthropic/commit/d7323791a81d7d9a28ed7a861fcfaea8b22397df))
* **plugin:** stat source_dir entries from the verified directory handle ([#618](https://github.com/ippontech/terraform-provider-anthropic/issues/618)) ([8b8d48a](https://github.com/ippontech/terraform-provider-anthropic/commit/8b8d48aa24505b880a18f1cd2fe33805d7a0f457))
* replace the retired claude-sonnet-4-5 in the model examples ([#613](https://github.com/ippontech/terraform-provider-anthropic/issues/613)) ([0ce1b4e](https://github.com/ippontech/terraform-provider-anthropic/commit/0ce1b4e6d2e8bb8c52eca81d891769f8e9bc8e6c))

### 📚 Documentation

* bind GitHub Actions federation rules to immutable repository IDs ([#611](https://github.com/ippontech/terraform-provider-anthropic/issues/611)) ([28dd469](https://github.com/ippontech/terraform-provider-anthropic/commit/28dd469e5cb095f81074eab262dccbb1de763385))

## [1.96.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.95.1...v1.96.0) (2026-11-21)

### ✨ Features

* **provider:** use the org:admin bearer for Admin API resources without admin_api_key ([#589](https://github.com/ippontech/terraform-provider-anthropic/issues/589)) ([12f1c0a](https://github.com/ippontech/terraform-provider-anthropic/commit/12f1c0aa931f5021112f41d9558629515a82e0ec))

### 🐛 Bug Fixes

* **deps:** update module golang.org/x/crypto to v0.59.0 [security] ([#579](https://github.com/ippontech/terraform-provider-anthropic/issues/579)) ([2d5c525](https://github.com/ippontech/terraform-provider-anthropic/commit/2d5c5257905509730a721442fe8be7ef4b190b31))

## [1.95.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.95.0...v1.95.1) (2026-11-18)

### 🐛 Bug Fixes

* **webhooks:** keep the update response when Update reads back after a secret regeneration ([#588](https://github.com/ippontech/terraform-provider-anthropic/issues/588)) ([e71105a](https://github.com/ippontech/terraform-provider-anthropic/commit/e71105a84b09cdd6d77205a48998b4ed38f39bea))

## [1.95.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.94.0...v1.95.0) (2026-11-17)

### ✨ Features

* **webhooks:** add experimental anthropic_webhook resource ([#571](https://github.com/ippontech/terraform-provider-anthropic/issues/571)) ([b931ff9](https://github.com/ippontech/terraform-provider-anthropic/commit/b931ff9e66a1c8dd67e4685a14ba17b3f09d9e3d))

### 🐛 Bug Fixes

* **deps:** update go toolchain directive to v1.27.4 [security] ([#575](https://github.com/ippontech/terraform-provider-anthropic/issues/575)) ([54981f2](https://github.com/ippontech/terraform-provider-anthropic/commit/54981f25253868c2af42a80d03bc21fd97058190))

## [1.94.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.93.0...v1.94.0) (2026-11-13)

### ✨ Features

* **provider:** back the standard client through WIF (api_federation) ([#507](https://github.com/ippontech/terraform-provider-anthropic/issues/507)) ([8884e16](https://github.com/ippontech/terraform-provider-anthropic/commit/8884e163c7fbeb74455045a539933580749b55ef)), closes [#304](https://github.com/ippontech/terraform-provider-anthropic/issues/304) [#494](https://github.com/ippontech/terraform-provider-anthropic/issues/494)

### 📚 Documentation

* define Experimental (provider) versus beta (Anthropic API) and relabel the platform blocks ([#566](https://github.com/ippontech/terraform-provider-anthropic/issues/566)) ([0efb15f](https://github.com/ippontech/terraform-provider-anthropic/commit/0efb15f0c1efa3e26717a6f0e9695dd4e124d8a1)), closes [#494](https://github.com/ippontech/terraform-provider-anthropic/issues/494)

## [1.93.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.92.0...v1.93.0) (2026-11-12)

### ✨ Features

* **provider:** use an `ant auth login` profile for the org:admin token ([#494](https://github.com/ippontech/terraform-provider-anthropic/issues/494)) ([fc6281c](https://github.com/ippontech/terraform-provider-anthropic/commit/fc6281c8f668b5580da9ad43a9c87058260dc10e)), closes [#283](https://github.com/ippontech/terraform-provider-anthropic/issues/283)

### 📚 Documentation

* note how to build golangci-lint for the pinned Go toolchain ([#563](https://github.com/ippontech/terraform-provider-anthropic/issues/563)) ([2ee12a7](https://github.com/ippontech/terraform-provider-anthropic/commit/2ee12a7dba8ca05803d3f96732a1431bbdd16dfe)), closes [#562](https://github.com/ippontech/terraform-provider-anthropic/issues/562) [#562](https://github.com/ippontech/terraform-provider-anthropic/issues/562)
* stop naming the Go toolchain version in CLAUDE.md and the Renovate notes ([#560](https://github.com/ippontech/terraform-provider-anthropic/issues/560)) ([9619284](https://github.com/ippontech/terraform-provider-anthropic/commit/9619284891211dee9752315fdcbf1ae16b1178b4))

## [1.92.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.91.3...v1.92.0) (2026-11-09)

### ✨ Features

* add anthropic_compliance_settings singleton resource ([#435](https://github.com/ippontech/terraform-provider-anthropic/issues/435)) ([083bb72](https://github.com/ippontech/terraform-provider-anthropic/commit/083bb7251c88f537c17a0896eeab68c78284c276)), closes [#58](https://github.com/ippontech/terraform-provider-anthropic/issues/58) [#58](https://github.com/ippontech/terraform-provider-anthropic/issues/58) [#58](https://github.com/ippontech/terraform-provider-anthropic/issues/58) [#460](https://github.com/ippontech/terraform-provider-anthropic/issues/460) [#278](https://github.com/ippontech/terraform-provider-anthropic/issues/278)
* add anthropic_external_key resource and data sources (CMEK) ([#434](https://github.com/ippontech/terraform-provider-anthropic/issues/434)) ([084a736](https://github.com/ippontech/terraform-provider-anthropic/commit/084a736cbd61d9932ebda57494780f4020019e4c)), closes [#399](https://github.com/ippontech/terraform-provider-anthropic/issues/399) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#58](https://github.com/ippontech/terraform-provider-anthropic/issues/58) [#58](https://github.com/ippontech/terraform-provider-anthropic/issues/58) [#277](https://github.com/ippontech/terraform-provider-anthropic/issues/277)
* add MCP tunnel and tunnel certificate resources ([#440](https://github.com/ippontech/terraform-provider-anthropic/issues/440)) ([b619266](https://github.com/ippontech/terraform-provider-anthropic/commit/b619266d2bfd8ba5a4660d93063da7167e89a200)), closes [#558](https://github.com/ippontech/terraform-provider-anthropic/issues/558) [#555](https://github.com/ippontech/terraform-provider-anthropic/issues/555) [#285](https://github.com/ippontech/terraform-provider-anthropic/issues/285)
* **api_key:** add scope, principal, expires_at; deprecate workspace_id ([#431](https://github.com/ippontech/terraform-provider-anthropic/issues/431)) ([67413b9](https://github.com/ippontech/terraform-provider-anthropic/commit/67413b9a06f8f91c3addb8b5c0210b48f2ba44fe)), closes [#399](https://github.com/ippontech/terraform-provider-anthropic/issues/399) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#58](https://github.com/ippontech/terraform-provider-anthropic/issues/58) [#276](https://github.com/ippontech/terraform-provider-anthropic/issues/276)
* **tunnels:** add the anthropic_tunnel_certificates data source ([#558](https://github.com/ippontech/terraform-provider-anthropic/issues/558)) ([f937151](https://github.com/ippontech/terraform-provider-anthropic/commit/f9371513b6f5471267685d9ff129759090543d90)), closes [#440](https://github.com/ippontech/terraform-provider-anthropic/issues/440) [#440](https://github.com/ippontech/terraform-provider-anthropic/issues/440) [#555](https://github.com/ippontech/terraform-provider-anthropic/issues/555) [#555](https://github.com/ippontech/terraform-provider-anthropic/issues/555)

### 🐛 Bug Fixes

* **deps:** update go dependencies ([#535](https://github.com/ippontech/terraform-provider-anthropic/issues/535)) ([d190e65](https://github.com/ippontech/terraform-provider-anthropic/commit/d190e657af4b9d39e060ae60567b282c14a0eb6c))
* **deps:** update module github.com/aws/aws-sdk-go-v2 to v1.47.7 ([#556](https://github.com/ippontech/terraform-provider-anthropic/issues/556)) ([6aee9bd](https://github.com/ippontech/terraform-provider-anthropic/commit/6aee9bd71dab828ca1d7a7235469f292224019e8))
* **plugin:** keep a plugin whose registration stays pending in state ([#559](https://github.com/ippontech/terraform-provider-anthropic/issues/559)) ([b936211](https://github.com/ippontech/terraform-provider-anthropic/commit/b936211a613b0d495c21f20fa7dc800b19fa62f1))
* **provider:** keep an ANTHROPIC_BASE_URL password out of error messages ([#553](https://github.com/ippontech/terraform-provider-anthropic/issues/553)) ([8f11c30](https://github.com/ippontech/terraform-provider-anthropic/commit/8f11c305839123961c1bde62e1573f3a9791b8c1)), closes [#549](https://github.com/ippontech/terraform-provider-anthropic/issues/549)

## [1.91.3](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.91.2...v1.91.3) (2026-11-08)

### 🐛 Bug Fixes

* **plugins:** read plugin source files through an os.Root and check each one ([#550](https://github.com/ippontech/terraform-provider-anthropic/issues/550)) ([364ff26](https://github.com/ippontech/terraform-provider-anthropic/commit/364ff26cb5782689e4324b0e7d376bb45fc1b7d1))
* **provider:** keep a gateway base URL password out of error messages ([#549](https://github.com/ippontech/terraform-provider-anthropic/issues/549)) ([5302c09](https://github.com/ippontech/terraform-provider-anthropic/commit/5302c0970596ef79d8359ad0b2b6d09d791316f3))

### 📚 Documentation

* **agent:** say what an unset version of a multiagent reference or skill follows ([#551](https://github.com/ippontech/terraform-provider-anthropic/issues/551)) ([8947696](https://github.com/ippontech/terraform-provider-anthropic/commit/89476968bb706cbc5d671ca36791112bfe8feb1c))
* **guides:** telemetry destinations verified on Claude Platform on AWS ([#552](https://github.com/ippontech/terraform-provider-anthropic/issues/552)) ([fac6cb6](https://github.com/ippontech/terraform-provider-anthropic/commit/fac6cb6094d098e7aeac810faf72b3c5506fd86b))

## [1.91.2](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.91.1...v1.91.2) (2026-11-05)

### 📚 Documentation

* **plugins:** file the plugin pages under Plugins ([#539](https://github.com/ippontech/terraform-provider-anthropic/issues/539)) ([9470cc4](https://github.com/ippontech/terraform-provider-anthropic/commit/9470cc479dfebcd572ea09403f0be223b6c6c8f6)), closes [#489](https://github.com/ippontech/terraform-provider-anthropic/issues/489) [#489](https://github.com/ippontech/terraform-provider-anthropic/issues/489) [#455](https://github.com/ippontech/terraform-provider-anthropic/issues/455) [#456](https://github.com/ippontech/terraform-provider-anthropic/issues/456) [#457](https://github.com/ippontech/terraform-provider-anthropic/issues/457)

## [1.91.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.91.0...v1.91.1) (2026-11-05)

### 🐛 Bug Fixes

* **skills:** store force_destroy when it changes on an existing skill ([#538](https://github.com/ippontech/terraform-provider-anthropic/issues/538)) ([a002dcc](https://github.com/ippontech/terraform-provider-anthropic/commit/a002dccab4e24b643d646543992054b3fea758f3))

## [1.91.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.90.0...v1.91.0) (2026-11-05)

### ✨ Features

* **plugins:** add plugin, version and marketplace data sources ([#457](https://github.com/ippontech/terraform-provider-anthropic/issues/457)) ([457d2ae](https://github.com/ippontech/terraform-provider-anthropic/commit/457d2aee75aff20049964eccada3e36c134954f0)), closes [#455](https://github.com/ippontech/terraform-provider-anthropic/issues/455) [#456](https://github.com/ippontech/terraform-provider-anthropic/issues/456) [#456](https://github.com/ippontech/terraform-provider-anthropic/issues/456) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#399](https://github.com/ippontech/terraform-provider-anthropic/issues/399) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#456](https://github.com/ippontech/terraform-provider-anthropic/issues/456) [#455](https://github.com/ippontech/terraform-provider-anthropic/issues/455) [#365](https://github.com/ippontech/terraform-provider-anthropic/issues/365) [#455](https://github.com/ippontech/terraform-provider-anthropic/issues/455)

## [1.90.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.89.0...v1.90.0) (2026-11-05)

### ✨ Features

* **plugins:** add plugin installation setting and marketplace settings ([#456](https://github.com/ippontech/terraform-provider-anthropic/issues/456)) ([0beb840](https://github.com/ippontech/terraform-provider-anthropic/commit/0beb84057871b9272050aec739cde2830824be44)), closes [#455](https://github.com/ippontech/terraform-provider-anthropic/issues/455) [#455](https://github.com/ippontech/terraform-provider-anthropic/issues/455) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#399](https://github.com/ippontech/terraform-provider-anthropic/issues/399) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#455](https://github.com/ippontech/terraform-provider-anthropic/issues/455) [#426](https://github.com/ippontech/terraform-provider-anthropic/issues/426) [#457](https://github.com/ippontech/terraform-provider-anthropic/issues/457) [#457](https://github.com/ippontech/terraform-provider-anthropic/issues/457)

## [1.89.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.88.0...v1.89.0) (2026-11-05)

### ✨ Features

* **plugins:** add anthropic_plugin and anthropic_plugin_version ([#455](https://github.com/ippontech/terraform-provider-anthropic/issues/455)) ([49f7edf](https://github.com/ippontech/terraform-provider-anthropic/commit/49f7edfd12aba3764cbe01b37c47e15a8614a3b1)), closes [#426](https://github.com/ippontech/terraform-provider-anthropic/issues/426) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#453](https://github.com/ippontech/terraform-provider-anthropic/issues/453) [#454](https://github.com/ippontech/terraform-provider-anthropic/issues/454) [#512](https://github.com/ippontech/terraform-provider-anthropic/issues/512) [#512](https://github.com/ippontech/terraform-provider-anthropic/issues/512) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#453](https://github.com/ippontech/terraform-provider-anthropic/issues/453) [#454](https://github.com/ippontech/terraform-provider-anthropic/issues/454) [#399](https://github.com/ippontech/terraform-provider-anthropic/issues/399) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#426](https://github.com/ippontech/terraform-provider-anthropic/issues/426) [#456](https://github.com/ippontech/terraform-provider-anthropic/issues/456) [#457](https://github.com/ippontech/terraform-provider-anthropic/issues/457)

## [1.88.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.87.0...v1.88.0) (2026-11-05)

### ✨ Features

* **invite:** add rbac_group_ids to anthropic_invite ([#512](https://github.com/ippontech/terraform-provider-anthropic/issues/512)) ([31662f1](https://github.com/ippontech/terraform-provider-anthropic/commit/31662f1ef820c1888c833e71b68b99f8fc8245bb)), closes [#453](https://github.com/ippontech/terraform-provider-anthropic/issues/453) [#453](https://github.com/ippontech/terraform-provider-anthropic/issues/453) [#427](https://github.com/ippontech/terraform-provider-anthropic/issues/427) [#399](https://github.com/ippontech/terraform-provider-anthropic/issues/399) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#453](https://github.com/ippontech/terraform-provider-anthropic/issues/453) [#453](https://github.com/ippontech/terraform-provider-anthropic/issues/453) [#279](https://github.com/ippontech/terraform-provider-anthropic/issues/279) [#453](https://github.com/ippontech/terraform-provider-anthropic/issues/453) [#279](https://github.com/ippontech/terraform-provider-anthropic/issues/279)

## [1.87.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.86.0...v1.87.0) (2026-11-05)

### ✨ Features

* add anthropic_spend_limit resource ([#454](https://github.com/ippontech/terraform-provider-anthropic/issues/454)) ([3f89c5a](https://github.com/ippontech/terraform-provider-anthropic/commit/3f89c5a31ce045e862b8f6720440d04c0744c04b)), closes [#426](https://github.com/ippontech/terraform-provider-anthropic/issues/426) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#453](https://github.com/ippontech/terraform-provider-anthropic/issues/453) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#453](https://github.com/ippontech/terraform-provider-anthropic/issues/453) [#399](https://github.com/ippontech/terraform-provider-anthropic/issues/399) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#426](https://github.com/ippontech/terraform-provider-anthropic/issues/426) [#148](https://github.com/ippontech/terraform-provider-anthropic/issues/148) [#147](https://github.com/ippontech/terraform-provider-anthropic/issues/147)

## [1.86.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.85.1...v1.86.0) (2026-11-05)

### ✨ Features

* add RBAC group and group member resources (Enterprise) ([#453](https://github.com/ippontech/terraform-provider-anthropic/issues/453)) ([7a84cb9](https://github.com/ippontech/terraform-provider-anthropic/commit/7a84cb971f00e29ee24c04139bd445c78af8948e)), closes [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#458](https://github.com/ippontech/terraform-provider-anthropic/issues/458) [#462](https://github.com/ippontech/terraform-provider-anthropic/issues/462) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#399](https://github.com/ippontech/terraform-provider-anthropic/issues/399) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#512](https://github.com/ippontech/terraform-provider-anthropic/issues/512) [#512](https://github.com/ippontech/terraform-provider-anthropic/issues/512) [#279](https://github.com/ippontech/terraform-provider-anthropic/issues/279)

## [1.85.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.85.0...v1.85.1) (2026-11-05)

### 📚 Documentation

* **guides:** Claude Platform on AWS and Claude Models on Google Cloud ([#462](https://github.com/ippontech/terraform-provider-anthropic/issues/462)) ([9683a35](https://github.com/ippontech/terraform-provider-anthropic/commit/9683a35158a39387eddca80a4f94df5abc2437b7)), closes [#458](https://github.com/ippontech/terraform-provider-anthropic/issues/458) [#461](https://github.com/ippontech/terraform-provider-anthropic/issues/461) [#446](https://github.com/ippontech/terraform-provider-anthropic/issues/446) [#460](https://github.com/ippontech/terraform-provider-anthropic/issues/460) [#386](https://github.com/ippontech/terraform-provider-anthropic/issues/386) [#387](https://github.com/ippontech/terraform-provider-anthropic/issues/387) [#460](https://github.com/ippontech/terraform-provider-anthropic/issues/460) [#461](https://github.com/ippontech/terraform-provider-anthropic/issues/461) [#380](https://github.com/ippontech/terraform-provider-anthropic/issues/380) [#460](https://github.com/ippontech/terraform-provider-anthropic/issues/460) [#460](https://github.com/ippontech/terraform-provider-anthropic/issues/460) [#388](https://github.com/ippontech/terraform-provider-anthropic/issues/388)

## [1.85.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.84.0...v1.85.0) (2026-11-05)

### ✨ Features

* **provider:** Claude Models on Google Cloud through a google_cloud block ([#461](https://github.com/ippontech/terraform-provider-anthropic/issues/461)) ([c741334](https://github.com/ippontech/terraform-provider-anthropic/commit/c741334853515452c4dd83eeb68612644604cb8b)), closes [#458](https://github.com/ippontech/terraform-provider-anthropic/issues/458) [#459](https://github.com/ippontech/terraform-provider-anthropic/issues/459) [#460](https://github.com/ippontech/terraform-provider-anthropic/issues/460) [#399](https://github.com/ippontech/terraform-provider-anthropic/issues/399) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#462](https://github.com/ippontech/terraform-provider-anthropic/issues/462) [#386](https://github.com/ippontech/terraform-provider-anthropic/issues/386) [#386](https://github.com/ippontech/terraform-provider-anthropic/issues/386) [#388](https://github.com/ippontech/terraform-provider-anthropic/issues/388) [#462](https://github.com/ippontech/terraform-provider-anthropic/issues/462) [#386](https://github.com/ippontech/terraform-provider-anthropic/issues/386) [#380](https://github.com/ippontech/terraform-provider-anthropic/issues/380) [#386](https://github.com/ippontech/terraform-provider-anthropic/issues/386) [#385](https://github.com/ippontech/terraform-provider-anthropic/issues/385) [#460](https://github.com/ippontech/terraform-provider-anthropic/issues/460) [#387](https://github.com/ippontech/terraform-provider-anthropic/issues/387)

## [1.84.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.83.0...v1.84.0) (2026-11-05)

### ✨ Features

* **provider:** Claude Platform on AWS through an aws block ([#460](https://github.com/ippontech/terraform-provider-anthropic/issues/460)) ([36dc846](https://github.com/ippontech/terraform-provider-anthropic/commit/36dc8461c55a80c571bd083c0e9c0f53a8fef912)), closes [#458](https://github.com/ippontech/terraform-provider-anthropic/issues/458) [#459](https://github.com/ippontech/terraform-provider-anthropic/issues/459) [#446](https://github.com/ippontech/terraform-provider-anthropic/issues/446) [#399](https://github.com/ippontech/terraform-provider-anthropic/issues/399) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#461](https://github.com/ippontech/terraform-provider-anthropic/issues/461) [#388](https://github.com/ippontech/terraform-provider-anthropic/issues/388) [#462](https://github.com/ippontech/terraform-provider-anthropic/issues/462) [#425](https://github.com/ippontech/terraform-provider-anthropic/issues/425) [#380](https://github.com/ippontech/terraform-provider-anthropic/issues/380) [#434](https://github.com/ippontech/terraform-provider-anthropic/issues/434) [#437](https://github.com/ippontech/terraform-provider-anthropic/issues/437) [#426](https://github.com/ippontech/terraform-provider-anthropic/issues/426) [#462](https://github.com/ippontech/terraform-provider-anthropic/issues/462) [#446](https://github.com/ippontech/terraform-provider-anthropic/issues/446) [#370](https://github.com/ippontech/terraform-provider-anthropic/issues/370) [#446](https://github.com/ippontech/terraform-provider-anthropic/issues/446) [#446](https://github.com/ippontech/terraform-provider-anthropic/issues/446) [#446](https://github.com/ippontech/terraform-provider-anthropic/issues/446) [#385](https://github.com/ippontech/terraform-provider-anthropic/issues/385) [#385](https://github.com/ippontech/terraform-provider-anthropic/issues/385) [#386](https://github.com/ippontech/terraform-provider-anthropic/issues/386)

## [1.83.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.82.0...v1.83.0) (2026-11-05)

### ✨ Features

* **admin:** send Admin API requests through a platform SDK client ([#459](https://github.com/ippontech/terraform-provider-anthropic/issues/459)) ([8ef3a53](https://github.com/ippontech/terraform-provider-anthropic/commit/8ef3a53c68f14ef83ac3c2331b1b4ff2591da556)), closes [#458](https://github.com/ippontech/terraform-provider-anthropic/issues/458) [#458](https://github.com/ippontech/terraform-provider-anthropic/issues/458) [#426](https://github.com/ippontech/terraform-provider-anthropic/issues/426) [#399](https://github.com/ippontech/terraform-provider-anthropic/issues/399) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#460](https://github.com/ippontech/terraform-provider-anthropic/issues/460) [#461](https://github.com/ippontech/terraform-provider-anthropic/issues/461) [#460](https://github.com/ippontech/terraform-provider-anthropic/issues/460) [#460](https://github.com/ippontech/terraform-provider-anthropic/issues/460) [#461](https://github.com/ippontech/terraform-provider-anthropic/issues/461) [#386](https://github.com/ippontech/terraform-provider-anthropic/issues/386) [#387](https://github.com/ippontech/terraform-provider-anthropic/issues/387) [#426](https://github.com/ippontech/terraform-provider-anthropic/issues/426) [#434](https://github.com/ippontech/terraform-provider-anthropic/issues/434) [#437](https://github.com/ippontech/terraform-provider-anthropic/issues/437) [#386](https://github.com/ippontech/terraform-provider-anthropic/issues/386) [#408](https://github.com/ippontech/terraform-provider-anthropic/issues/408) [#406](https://github.com/ippontech/terraform-provider-anthropic/issues/406) [#385](https://github.com/ippontech/terraform-provider-anthropic/issues/385)

## [1.82.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.81.1...v1.82.0) (2026-11-05)

### ✨ Features

* **provider:** platform registry and gateway 404 guard ([#458](https://github.com/ippontech/terraform-provider-anthropic/issues/458)) ([c62a70a](https://github.com/ippontech/terraform-provider-anthropic/commit/c62a70a03e677a2bd548de33f4f897aa0daed6c2)), closes [#425](https://github.com/ippontech/terraform-provider-anthropic/issues/425) [#333](https://github.com/ippontech/terraform-provider-anthropic/issues/333) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#399](https://github.com/ippontech/terraform-provider-anthropic/issues/399) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#460](https://github.com/ippontech/terraform-provider-anthropic/issues/460) [#459](https://github.com/ippontech/terraform-provider-anthropic/issues/459) [#460](https://github.com/ippontech/terraform-provider-anthropic/issues/460) [#461](https://github.com/ippontech/terraform-provider-anthropic/issues/461) [#462](https://github.com/ippontech/terraform-provider-anthropic/issues/462) [#386](https://github.com/ippontech/terraform-provider-anthropic/issues/386) [#387](https://github.com/ippontech/terraform-provider-anthropic/issues/387) [#386](https://github.com/ippontech/terraform-provider-anthropic/issues/386) [#384](https://github.com/ippontech/terraform-provider-anthropic/issues/384)

## [1.81.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.81.0...v1.81.1) (2026-11-04)

### 📚 Documentation

* **release:** drop the manual approval of the signing job ([#533](https://github.com/ippontech/terraform-provider-anthropic/issues/533)) ([325670e](https://github.com/ippontech/terraform-provider-anthropic/commit/325670e5aa0df16588bba7a5c4c09fd4906e826d))

## [1.81.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.80.0...v1.81.0) (2026-11-04)

### ✨ Features

* **federation_issuer:** expose poll_status and jwks_polling_disabled ([#441](https://github.com/ippontech/terraform-provider-anthropic/issues/441)) ([3bdf737](https://github.com/ippontech/terraform-provider-anthropic/commit/3bdf73752d85c31af72b7e973adeef287e55fd19)), closes [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#399](https://github.com/ippontech/terraform-provider-anthropic/issues/399) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137) [#58](https://github.com/ippontech/terraform-provider-anthropic/issues/58) [#282](https://github.com/ippontech/terraform-provider-anthropic/issues/282)

## [1.80.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.79.0...v1.80.0) (2026-11-04)

### ✨ Features

* add anthropic_telemetry_destination resource ([#437](https://github.com/ippontech/terraform-provider-anthropic/issues/437)) ([cf1d06b](https://github.com/ippontech/terraform-provider-anthropic/commit/cf1d06bb416a0b59f68b5d5f8e22b9a51215435d)), closes [#426](https://github.com/ippontech/terraform-provider-anthropic/issues/426) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#436](https://github.com/ippontech/terraform-provider-anthropic/issues/436) [#442](https://github.com/ippontech/terraform-provider-anthropic/issues/442) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#399](https://github.com/ippontech/terraform-provider-anthropic/issues/399) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#58](https://github.com/ippontech/terraform-provider-anthropic/issues/58) [#426](https://github.com/ippontech/terraform-provider-anthropic/issues/426) [#58](https://github.com/ippontech/terraform-provider-anthropic/issues/58) [#364](https://github.com/ippontech/terraform-provider-anthropic/issues/364) [#436](https://github.com/ippontech/terraform-provider-anthropic/issues/436)

## [1.79.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.78.0...v1.79.0) (2026-11-04)

### ✨ Features

* **service_account_workspace:** update workspace_role in place ([#442](https://github.com/ippontech/terraform-provider-anthropic/issues/442)) ([aefe0b0](https://github.com/ippontech/terraform-provider-anthropic/commit/aefe0b08eb533a25fdd080022275d537e0b8437b)), closes [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#399](https://github.com/ippontech/terraform-provider-anthropic/issues/399) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137) [#58](https://github.com/ippontech/terraform-provider-anthropic/issues/58) [#361](https://github.com/ippontech/terraform-provider-anthropic/issues/361)

## [1.78.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.77.0...v1.78.0) (2026-11-04)

### ✨ Features

* add anthropic_organization_webhook resource ([#436](https://github.com/ippontech/terraform-provider-anthropic/issues/436)) ([81550c9](https://github.com/ippontech/terraform-provider-anthropic/commit/81550c98a047ca07d73e11762712fa45a6d97801)), closes [#426](https://github.com/ippontech/terraform-provider-anthropic/issues/426) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#399](https://github.com/ippontech/terraform-provider-anthropic/issues/399) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#58](https://github.com/ippontech/terraform-provider-anthropic/issues/58) [#426](https://github.com/ippontech/terraform-provider-anthropic/issues/426) [#58](https://github.com/ippontech/terraform-provider-anthropic/issues/58) [#458](https://github.com/ippontech/terraform-provider-anthropic/issues/458) [#460](https://github.com/ippontech/terraform-provider-anthropic/issues/460) [#363](https://github.com/ippontech/terraform-provider-anthropic/issues/363) [#437](https://github.com/ippontech/terraform-provider-anthropic/issues/437)

## [1.77.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.76.0...v1.77.0) (2026-11-04)

### ✨ Features

* **message:** speed, cache diagnostics and thinking between_tools ([#452](https://github.com/ippontech/terraform-provider-anthropic/issues/452)) ([255820f](https://github.com/ippontech/terraform-provider-anthropic/commit/255820f6bd0d5ab9252a53d0e8ab132e7c1f2fdb)), closes [#425](https://github.com/ippontech/terraform-provider-anthropic/issues/425) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#451](https://github.com/ippontech/terraform-provider-anthropic/issues/451) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#399](https://github.com/ippontech/terraform-provider-anthropic/issues/399) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#421](https://github.com/ippontech/terraform-provider-anthropic/issues/421) [#374](https://github.com/ippontech/terraform-provider-anthropic/issues/374)

## [1.76.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.75.0...v1.76.0) (2026-11-04)

### ✨ Features

* **message:** deprecate temperature on anthropic_message ([#451](https://github.com/ippontech/terraform-provider-anthropic/issues/451)) ([2117783](https://github.com/ippontech/terraform-provider-anthropic/commit/21177839bef04b29a043709e0bf4a9ed5ad18d28)), closes [#425](https://github.com/ippontech/terraform-provider-anthropic/issues/425) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#399](https://github.com/ippontech/terraform-provider-anthropic/issues/399) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#284](https://github.com/ippontech/terraform-provider-anthropic/issues/284) [#192](https://github.com/ippontech/terraform-provider-anthropic/issues/192) [#284](https://github.com/ippontech/terraform-provider-anthropic/issues/284) [#192](https://github.com/ippontech/terraform-provider-anthropic/issues/192)

## [1.75.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.74.1...v1.75.0) (2026-11-04)

### ✨ Features

* **models:** lifecycle, deprecation and retirement dates, model line ([#450](https://github.com/ippontech/terraform-provider-anthropic/issues/450)) ([1b1034d](https://github.com/ippontech/terraform-provider-anthropic/commit/1b1034d00e750014e2d434760aca391960d93666)), closes [#425](https://github.com/ippontech/terraform-provider-anthropic/issues/425) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#399](https://github.com/ippontech/terraform-provider-anthropic/issues/399) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#373](https://github.com/ippontech/terraform-provider-anthropic/issues/373)

## [1.74.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.74.0...v1.74.1) (2026-11-04)

### 🐛 Bug Fixes

* **agent:** send every input_schema keyword of custom tools ([#448](https://github.com/ippontech/terraform-provider-anthropic/issues/448)) ([e438417](https://github.com/ippontech/terraform-provider-anthropic/commit/e43841764fb8048b2c43ac9ba297f4c3bc26a347)), closes [#425](https://github.com/ippontech/terraform-provider-anthropic/issues/425) [#443](https://github.com/ippontech/terraform-provider-anthropic/issues/443) [#444](https://github.com/ippontech/terraform-provider-anthropic/issues/444) [#447](https://github.com/ippontech/terraform-provider-anthropic/issues/447) [#412](https://github.com/ippontech/terraform-provider-anthropic/issues/412) [#412](https://github.com/ippontech/terraform-provider-anthropic/issues/412) [#395](https://github.com/ippontech/terraform-provider-anthropic/issues/395) [#425](https://github.com/ippontech/terraform-provider-anthropic/issues/425) [#376](https://github.com/ippontech/terraform-provider-anthropic/issues/376)

## [1.74.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.73.0...v1.74.0) (2026-11-04)

### ✨ Features

* **agent:** support the multiagent_20261001 configuration ([#447](https://github.com/ippontech/terraform-provider-anthropic/issues/447)) ([30dc6c9](https://github.com/ippontech/terraform-provider-anthropic/commit/30dc6c97627f08b4ba61f268338cf426ba5a7b00)), closes [#425](https://github.com/ippontech/terraform-provider-anthropic/issues/425) [#443](https://github.com/ippontech/terraform-provider-anthropic/issues/443) [#444](https://github.com/ippontech/terraform-provider-anthropic/issues/444) [#445](https://github.com/ippontech/terraform-provider-anthropic/issues/445) [#446](https://github.com/ippontech/terraform-provider-anthropic/issues/446) [#425](https://github.com/ippontech/terraform-provider-anthropic/issues/425) [#395](https://github.com/ippontech/terraform-provider-anthropic/issues/395) [#425](https://github.com/ippontech/terraform-provider-anthropic/issues/425) [#444](https://github.com/ippontech/terraform-provider-anthropic/issues/444) [#446](https://github.com/ippontech/terraform-provider-anthropic/issues/446) [#369](https://github.com/ippontech/terraform-provider-anthropic/issues/369)

## [1.73.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.72.0...v1.73.0) (2026-11-04)

### ✨ Features

* **agent:** add execution_identity ([#446](https://github.com/ippontech/terraform-provider-anthropic/issues/446)) ([97f4d1e](https://github.com/ippontech/terraform-provider-anthropic/commit/97f4d1e4a1eb29abd281801183e5a69bb6141bf3)), closes [#425](https://github.com/ippontech/terraform-provider-anthropic/issues/425) [#443](https://github.com/ippontech/terraform-provider-anthropic/issues/443) [#444](https://github.com/ippontech/terraform-provider-anthropic/issues/444) [#445](https://github.com/ippontech/terraform-provider-anthropic/issues/445) [#460](https://github.com/ippontech/terraform-provider-anthropic/issues/460) [#395](https://github.com/ippontech/terraform-provider-anthropic/issues/395) [#425](https://github.com/ippontech/terraform-provider-anthropic/issues/425) [#460](https://github.com/ippontech/terraform-provider-anthropic/issues/460) [#460](https://github.com/ippontech/terraform-provider-anthropic/issues/460) [#460](https://github.com/ippontech/terraform-provider-anthropic/issues/460) [#460](https://github.com/ippontech/terraform-provider-anthropic/issues/460) [#462](https://github.com/ippontech/terraform-provider-anthropic/issues/462) [#370](https://github.com/ippontech/terraform-provider-anthropic/issues/370)

## [1.72.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.71.0...v1.72.0) (2026-11-04)

### ✨ Features

* **agent:** add url_sources to the web_fetch tool config ([#445](https://github.com/ippontech/terraform-provider-anthropic/issues/445)) ([a37d3b3](https://github.com/ippontech/terraform-provider-anthropic/commit/a37d3b33837e06cf257134c2407f941c6c7c4498)), closes [#425](https://github.com/ippontech/terraform-provider-anthropic/issues/425) [#443](https://github.com/ippontech/terraform-provider-anthropic/issues/443) [#444](https://github.com/ippontech/terraform-provider-anthropic/issues/444) [#395](https://github.com/ippontech/terraform-provider-anthropic/issues/395) [#425](https://github.com/ippontech/terraform-provider-anthropic/issues/425) [#371](https://github.com/ippontech/terraform-provider-anthropic/issues/371)

## [1.71.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.70.0...v1.71.0) (2026-11-04)

### ✨ Features

* **agent:** support the auto permission policy ([#444](https://github.com/ippontech/terraform-provider-anthropic/issues/444)) ([a71f966](https://github.com/ippontech/terraform-provider-anthropic/commit/a71f966d7be8518fa3bf179f40f8fc3ac7722067)), closes [#425](https://github.com/ippontech/terraform-provider-anthropic/issues/425) [#443](https://github.com/ippontech/terraform-provider-anthropic/issues/443) [#510](https://github.com/ippontech/terraform-provider-anthropic/issues/510) [#510](https://github.com/ippontech/terraform-provider-anthropic/issues/510) [#395](https://github.com/ippontech/terraform-provider-anthropic/issues/395) [#425](https://github.com/ippontech/terraform-provider-anthropic/issues/425) [#273](https://github.com/ippontech/terraform-provider-anthropic/issues/273) [#510](https://github.com/ippontech/terraform-provider-anthropic/issues/510) [#510](https://github.com/ippontech/terraform-provider-anthropic/issues/510)

## [1.70.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.69.2...v1.70.0) (2026-11-04)

### ✨ Features

* **agent:** add web_search and web_fetch tool options ([#443](https://github.com/ippontech/terraform-provider-anthropic/issues/443)) ([3c4bf79](https://github.com/ippontech/terraform-provider-anthropic/commit/3c4bf792eb0fff77724bfabf29aa33f406142d61)), closes [#510](https://github.com/ippontech/terraform-provider-anthropic/issues/510) [#395](https://github.com/ippontech/terraform-provider-anthropic/issues/395) [#275](https://github.com/ippontech/terraform-provider-anthropic/issues/275) [#275](https://github.com/ippontech/terraform-provider-anthropic/issues/275) [#395](https://github.com/ippontech/terraform-provider-anthropic/issues/395)

## [1.69.2](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.69.1...v1.69.2) (2026-11-04)

### 🐛 Bug Fixes

* **invite:** describe the roles the API can actually assign ([#428](https://github.com/ippontech/terraform-provider-anthropic/issues/428)) ([d089f0f](https://github.com/ippontech/terraform-provider-anthropic/commit/d089f0ff24dfe2e9b99c628e6dbd404a0cb999b7)), closes [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#427](https://github.com/ippontech/terraform-provider-anthropic/issues/427) [#492](https://github.com/ippontech/terraform-provider-anthropic/issues/492) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#58](https://github.com/ippontech/terraform-provider-anthropic/issues/58) [#58](https://github.com/ippontech/terraform-provider-anthropic/issues/58) [#368](https://github.com/ippontech/terraform-provider-anthropic/issues/368) [#527](https://github.com/ippontech/terraform-provider-anthropic/issues/527)

## [1.69.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.69.0...v1.69.1) (2026-11-04)

### 📚 Documentation

* **provider:** say which key each organization endpoint accepts ([#427](https://github.com/ippontech/terraform-provider-anthropic/issues/427)) ([c271eda](https://github.com/ippontech/terraform-provider-anthropic/commit/c271eda94492a9dba8cacb601b53eda324bac6d9)), closes [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#367](https://github.com/ippontech/terraform-provider-anthropic/issues/367) [#433](https://github.com/ippontech/terraform-provider-anthropic/issues/433)

## [1.69.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.68.0...v1.69.0) (2026-11-04)

### ✨ Features

* add anthropic_workspace_rate_limit resource ([#433](https://github.com/ippontech/terraform-provider-anthropic/issues/433)) ([ab065cf](https://github.com/ippontech/terraform-provider-anthropic/commit/ab065cfd42549f3f719cee952b35addfe4f98d8d)), closes [#432](https://github.com/ippontech/terraform-provider-anthropic/issues/432) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#58](https://github.com/ippontech/terraform-provider-anthropic/issues/58) [#362](https://github.com/ippontech/terraform-provider-anthropic/issues/362)

## [1.68.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.67.0...v1.68.0) (2026-11-04)

### ✨ Features

* **workspace_rate_limits:** include_inherited, per-limit source, group ([#432](https://github.com/ippontech/terraform-provider-anthropic/issues/432)) ([ab1b9e6](https://github.com/ippontech/terraform-provider-anthropic/commit/ab1b9e67d9b7aae324149289f7e6ace7980ce206)), closes [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#280](https://github.com/ippontech/terraform-provider-anthropic/issues/280)

## [1.67.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.66.0...v1.67.0) (2026-11-04)

### ✨ Features

* **admin:** per-request headers and raw bodies in the Admin API client ([#426](https://github.com/ippontech/terraform-provider-anthropic/issues/426)) ([9171354](https://github.com/ippontech/terraform-provider-anthropic/commit/9171354ba85537ab2c9ddd5fa1b15cfc633e29e8)), closes [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#436](https://github.com/ippontech/terraform-provider-anthropic/issues/436) [#437](https://github.com/ippontech/terraform-provider-anthropic/issues/437) [#454](https://github.com/ippontech/terraform-provider-anthropic/issues/454) [#455](https://github.com/ippontech/terraform-provider-anthropic/issues/455) [#459](https://github.com/ippontech/terraform-provider-anthropic/issues/459) [#454](https://github.com/ippontech/terraform-provider-anthropic/issues/454)

## [1.66.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.65.0...v1.66.0) (2026-11-04)

### ✨ Features

* **vault_credential:** add injection_location to environment_variable ([#439](https://github.com/ippontech/terraform-provider-anthropic/issues/439)) ([bf1d461](https://github.com/ippontech/terraform-provider-anthropic/commit/bf1d4611c01c5b2ab81c92dcc346d7613f6bf0b4)), closes [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#419](https://github.com/ippontech/terraform-provider-anthropic/issues/419) [#281](https://github.com/ippontech/terraform-provider-anthropic/issues/281)

## [1.65.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.64.1...v1.65.0) (2026-11-04)

### ✨ Features

* add vault data sources ([#438](https://github.com/ippontech/terraform-provider-anthropic/issues/438)) ([5556d54](https://github.com/ippontech/terraform-provider-anthropic/commit/5556d54b6ee432587e4dc60de2dcab926f66446c)), closes [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#418](https://github.com/ippontech/terraform-provider-anthropic/issues/418) [#418](https://github.com/ippontech/terraform-provider-anthropic/issues/418) [#360](https://github.com/ippontech/terraform-provider-anthropic/issues/360)

## [1.64.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.64.0...v1.64.1) (2026-11-03)

### 📚 Documentation

* **claude:** split CLAUDE.md into repo-wide rules and per-service files ([#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398)) ([e019db9](https://github.com/ippontech/terraform-provider-anthropic/commit/e019db99f8416522a7bb7b39100d975d9251ecf6)), closes [#492](https://github.com/ippontech/terraform-provider-anthropic/issues/492) [#496](https://github.com/ippontech/terraform-provider-anthropic/issues/496) [#497](https://github.com/ippontech/terraform-provider-anthropic/issues/497) [#515](https://github.com/ippontech/terraform-provider-anthropic/issues/515) [#528](https://github.com/ippontech/terraform-provider-anthropic/issues/528) [#497](https://github.com/ippontech/terraform-provider-anthropic/issues/497) [#395](https://github.com/ippontech/terraform-provider-anthropic/issues/395) [#396](https://github.com/ippontech/terraform-provider-anthropic/issues/396) [#397](https://github.com/ippontech/terraform-provider-anthropic/issues/397) [#395](https://github.com/ippontech/terraform-provider-anthropic/issues/395) [#358](https://github.com/ippontech/terraform-provider-anthropic/issues/358) [#397](https://github.com/ippontech/terraform-provider-anthropic/issues/397) [#333](https://github.com/ippontech/terraform-provider-anthropic/issues/333) [#343](https://github.com/ippontech/terraform-provider-anthropic/issues/343) [#410](https://github.com/ippontech/terraform-provider-anthropic/issues/410) [#395](https://github.com/ippontech/terraform-provider-anthropic/issues/395) [#395](https://github.com/ippontech/terraform-provider-anthropic/issues/395) [#358](https://github.com/ippontech/terraform-provider-anthropic/issues/358) [#397](https://github.com/ippontech/terraform-provider-anthropic/issues/397) [#333](https://github.com/ippontech/terraform-provider-anthropic/issues/333) [#396](https://github.com/ippontech/terraform-provider-anthropic/issues/396) [#235](https://github.com/ippontech/terraform-provider-anthropic/issues/235)

## [1.64.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.63.12...v1.64.0) (2026-11-03)

### ✨ Features

* **workspaces:** include_default on the workspaces data source ([#429](https://github.com/ippontech/terraform-provider-anthropic/issues/429)) ([63562e1](https://github.com/ippontech/terraform-provider-anthropic/commit/63562e10ba9cff32a623ade1033ea9e057f3740a)), closes [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#375](https://github.com/ippontech/terraform-provider-anthropic/issues/375) [#431](https://github.com/ippontech/terraform-provider-anthropic/issues/431)

## [1.63.12](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.63.11...v1.63.12) (2026-11-03)

### 🐛 Bug Fixes

* **count_tokens:** send cache_control when ttl is unset ([#430](https://github.com/ippontech/terraform-provider-anthropic/issues/430)) ([865c5fd](https://github.com/ippontech/terraform-provider-anthropic/commit/865c5fda714a78c27348b1befab05d822a3f9309)), closes [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#405](https://github.com/ippontech/terraform-provider-anthropic/issues/405)

## [1.63.11](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.63.10...v1.63.11) (2026-11-03)

### 🐛 Bug Fixes

* **agent:** revert out-of-band changes to toolset defaults and per-tool configs ([#510](https://github.com/ippontech/terraform-provider-anthropic/issues/510)) ([6e7b5be](https://github.com/ippontech/terraform-provider-anthropic/commit/6e7b5be078577e6e70413c81b89940c54e413d21)), closes [#412](https://github.com/ippontech/terraform-provider-anthropic/issues/412) [#413](https://github.com/ippontech/terraform-provider-anthropic/issues/413) [#443](https://github.com/ippontech/terraform-provider-anthropic/issues/443) [#448](https://github.com/ippontech/terraform-provider-anthropic/issues/448) [#463](https://github.com/ippontech/terraform-provider-anthropic/issues/463) [#486](https://github.com/ippontech/terraform-provider-anthropic/issues/486) [#444](https://github.com/ippontech/terraform-provider-anthropic/issues/444) [#444](https://github.com/ippontech/terraform-provider-anthropic/issues/444) [#395](https://github.com/ippontech/terraform-provider-anthropic/issues/395) [#395](https://github.com/ippontech/terraform-provider-anthropic/issues/395) [#395](https://github.com/ippontech/terraform-provider-anthropic/issues/395) [#499](https://github.com/ippontech/terraform-provider-anthropic/issues/499) [#395](https://github.com/ippontech/terraform-provider-anthropic/issues/395) [#508](https://github.com/ippontech/terraform-provider-anthropic/issues/508) [#499](https://github.com/ippontech/terraform-provider-anthropic/issues/499) [#395](https://github.com/ippontech/terraform-provider-anthropic/issues/395) [#499](https://github.com/ippontech/terraform-provider-anthropic/issues/499) [#509](https://github.com/ippontech/terraform-provider-anthropic/issues/509) [#444](https://github.com/ippontech/terraform-provider-anthropic/issues/444) [#499](https://github.com/ippontech/terraform-provider-anthropic/issues/499) [#508](https://github.com/ippontech/terraform-provider-anthropic/issues/508)

## [1.63.10](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.63.9...v1.63.10) (2026-11-03)

### 📚 Documentation

* **release:** explain why the signing key never expires ([#530](https://github.com/ippontech/terraform-provider-anthropic/issues/530)) ([1b4bf58](https://github.com/ippontech/terraform-provider-anthropic/commit/1b4bf5874c3b87c6b1aed408d7e024b8058ec79b)), closes [#491](https://github.com/ippontech/terraform-provider-anthropic/issues/491) [#491](https://github.com/ippontech/terraform-provider-anthropic/issues/491)

## [1.63.9](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.63.8...v1.63.9) (2026-11-03)

### 📚 Documentation

* **release:** register the signing key on the OpenTofu Registry ([#491](https://github.com/ippontech/terraform-provider-anthropic/issues/491)) ([0cc5c0b](https://github.com/ippontech/terraform-provider-anthropic/commit/0cc5c0bbf57ad3930055e288e7784917451507f5)), closes [#490](https://github.com/ippontech/terraform-provider-anthropic/issues/490) [opentofu/registry#6283](https://github.com/opentofu/registry/issues/6283)

## [1.63.8](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.63.7...v1.63.8) (2026-11-02)

### 📚 Documentation

* **license:** replace LICENSE with the official MPL-2.0 text ([#496](https://github.com/ippontech/terraform-provider-anthropic/issues/496)) ([91ce79e](https://github.com/ippontech/terraform-provider-anthropic/commit/91ce79efe769ecf204f2f86986872f61da2d6d78)), closes [#493](https://github.com/ippontech/terraform-provider-anthropic/issues/493) [#4](https://github.com/ippontech/terraform-provider-anthropic/issues/4)

## [1.63.7](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.63.6...v1.63.7) (2026-11-02)

### 🐛 Bug Fixes

* **deps:** update module golang.org/x/net to v0.62.0 [security] ([#515](https://github.com/ippontech/terraform-provider-anthropic/issues/515)) ([98708d8](https://github.com/ippontech/terraform-provider-anthropic/commit/98708d8c8c5dec84b12900621300ec4617ac2a01))

## [1.63.6](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.63.5...v1.63.6) (2026-11-02)

### 📚 Documentation

* **readme:** credit contributors with a contrib.rocks widget ([#528](https://github.com/ippontech/terraform-provider-anthropic/issues/528)) ([db04063](https://github.com/ippontech/terraform-provider-anthropic/commit/db0406301fdae58c711d6b1613c29984a1f879cd))

## [1.63.5](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.63.4...v1.63.5) (2026-11-02)

### 🐛 Bug Fixes

* **organization-members:** skip the API call when only remove_on_destroy changes ([#492](https://github.com/ippontech/terraform-provider-anthropic/issues/492)) ([d78a456](https://github.com/ippontech/terraform-provider-anthropic/commit/d78a4563ee28a193c899aaa699ea7c0de3ecbc28))

## [1.63.4](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.63.3...v1.63.4) (2026-10-30)

### 🐛 Bug Fixes

* **deps:** update go toolchain directive to v1.27.3 ([#509](https://github.com/ippontech/terraform-provider-anthropic/issues/509)) ([f6f3b0b](https://github.com/ippontech/terraform-provider-anthropic/commit/f6f3b0bf24136736f6df7a1d7a56458c926ab4a5))

## [1.63.3](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.63.2...v1.63.3) (2026-10-29)

### 🐛 Bug Fixes

* **deps:** build with Go 1.26.10 and scan for vulnerabilities on every PR ([#397](https://github.com/ippontech/terraform-provider-anthropic/issues/397)) ([bdc85bf](https://github.com/ippontech/terraform-provider-anthropic/commit/bdc85bf15a72d7114a2bdc70ed5430f91230e5a0)), closes [#395](https://github.com/ippontech/terraform-provider-anthropic/issues/395) [#396](https://github.com/ippontech/terraform-provider-anthropic/issues/396) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#292](https://github.com/ippontech/terraform-provider-anthropic/issues/292) [#351](https://github.com/ippontech/terraform-provider-anthropic/issues/351) [#395](https://github.com/ippontech/terraform-provider-anthropic/issues/395) [#396](https://github.com/ippontech/terraform-provider-anthropic/issues/396) [#380](https://github.com/ippontech/terraform-provider-anthropic/issues/380)

## [1.63.2](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.63.1...v1.63.2) (2026-10-29)

### 🐛 Bug Fixes

* **agent:** surface out-of-band tool configs and MCP toolsets on read ([#395](https://github.com/ippontech/terraform-provider-anthropic/issues/395)) ([6a279f1](https://github.com/ippontech/terraform-provider-anthropic/commit/6a279f1c380d683bfb16827c5120e899ef5c4d74)), closes [#396](https://github.com/ippontech/terraform-provider-anthropic/issues/396) [#397](https://github.com/ippontech/terraform-provider-anthropic/issues/397) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#398](https://github.com/ippontech/terraform-provider-anthropic/issues/398) [#396](https://github.com/ippontech/terraform-provider-anthropic/issues/396) [#397](https://github.com/ippontech/terraform-provider-anthropic/issues/397)

## [1.63.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.63.0...v1.63.1) (2026-10-29)

### 🐛 Bug Fixes

* **federation:** map the read-back after a federation rule update ([#358](https://github.com/ippontech/terraform-provider-anthropic/issues/358)) ([29847cd](https://github.com/ippontech/terraform-provider-anthropic/commit/29847cd028e272c0923929ba737d4b9a095b31d2)), closes [#243](https://github.com/ippontech/terraform-provider-anthropic/issues/243)

## [1.63.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.62.1...v1.63.0) (2026-10-29)

### ✨ Features

* **provider:** workspace_id argument sending the anthropic-workspace-id header ([#333](https://github.com/ippontech/terraform-provider-anthropic/issues/333)) ([d3548b6](https://github.com/ippontech/terraform-provider-anthropic/commit/d3548b68bd02ccd555d3a9c954ef3ecb1e8c0fd0)), closes [#322](https://github.com/ippontech/terraform-provider-anthropic/issues/322) [#283](https://github.com/ippontech/terraform-provider-anthropic/issues/283)

## [1.62.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.62.0...v1.62.1) (2026-10-29)

### 🐛 Bug Fixes

* **deps:** update module golang.org/x/text to v0.42.0 ([#292](https://github.com/ippontech/terraform-provider-anthropic/issues/292)) ([2c3c0d0](https://github.com/ippontech/terraform-provider-anthropic/commit/2c3c0d093a6e4199002b317cfba892ea5bd19cf0))

## [1.62.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.61.1...v1.62.0) (2026-10-28)

### ✨ Features

* **organization-members:** adopt existing organization members on create ([#332](https://github.com/ippontech/terraform-provider-anthropic/issues/332)) ([8d108f5](https://github.com/ippontech/terraform-provider-anthropic/commit/8d108f59aaba059f313416a3b6f44072b319fe22)), closes [#330](https://github.com/ippontech/terraform-provider-anthropic/issues/330)

## [1.61.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.61.0...v1.61.1) (2026-10-28)

### 🐛 Bug Fixes

* **invite:** retain completed organization invites in state ([#330](https://github.com/ippontech/terraform-provider-anthropic/issues/330)) ([6d8bed8](https://github.com/ippontech/terraform-provider-anthropic/commit/6d8bed89afa087d7afb5cf88f43c794632c60f56))

## [1.61.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.60.0...v1.61.0) (2026-10-13)

### ✨ Features

* **provider:** obtain the org:admin token through workload identity federation ([#322](https://github.com/ippontech/terraform-provider-anthropic/issues/322)) ([a2455df](https://github.com/ippontech/terraform-provider-anthropic/commit/a2455df835fa17282f9e8db7943cb486e24b6fbb)), closes [#304](https://github.com/ippontech/terraform-provider-anthropic/issues/304)

## [1.60.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.59.0...v1.60.0) (2026-10-08)

### ✨ Features

* **message:** add stop_sequences, metadata, service_tier, inference_geo, thinking, output_config and cache_control ([#316](https://github.com/ippontech/terraform-provider-anthropic/issues/316)) ([52a55be](https://github.com/ippontech/terraform-provider-anthropic/commit/52a55be82dd1c6211f30d383ba91e8d1afe96f4a)), closes [#312](https://github.com/ippontech/terraform-provider-anthropic/issues/312) [#192](https://github.com/ippontech/terraform-provider-anthropic/issues/192) [#92](https://github.com/ippontech/terraform-provider-anthropic/issues/92)

## [1.59.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.58.0...v1.59.0) (2026-10-08)

### ✨ Features

* **workspace:** expose tags, external_key_id, compartment_id, inference_data_retention and user_profile_id ([#315](https://github.com/ippontech/terraform-provider-anthropic/issues/315)) ([4a3b07b](https://github.com/ippontech/terraform-provider-anthropic/commit/4a3b07b1e211197c24c295c00adb0e3a03e2fd07)), closes [#139](https://github.com/ippontech/terraform-provider-anthropic/issues/139)

## [1.58.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.57.0...v1.58.0) (2026-10-08)

### ✨ Features

* **files:** add anthropic_file and anthropic_files data sources ([#314](https://github.com/ippontech/terraform-provider-anthropic/issues/314)) ([001cc28](https://github.com/ippontech/terraform-provider-anthropic/commit/001cc28e1f42b68b9338ec7eb59b3417af59ebfb)), closes [#87](https://github.com/ippontech/terraform-provider-anthropic/issues/87)

## [1.57.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.56.1...v1.57.0) (2026-10-08)

### ✨ Features

* **count_tokens:** add thinking, output_config and cache_control parameters ([#313](https://github.com/ippontech/terraform-provider-anthropic/issues/313)) ([730f650](https://github.com/ippontech/terraform-provider-anthropic/commit/730f65063d7399a34ed6c9bc688b2dabc9f073a6)), closes [#93](https://github.com/ippontech/terraform-provider-anthropic/issues/93)

## [1.56.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.56.0...v1.56.1) (2026-10-08)

### 📚 Documentation

* restore the separator in the CLAUDE.md anthropic_agent entry ([#311](https://github.com/ippontech/terraform-provider-anthropic/issues/311)) ([3a893c6](https://github.com/ippontech/terraform-provider-anthropic/commit/3a893c6b125c26ad44e6b09546ff36da972be1ef)), closes [#310](https://github.com/ippontech/terraform-provider-anthropic/issues/310) [#309](https://github.com/ippontech/terraform-provider-anthropic/issues/309)

## [1.56.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.55.0...v1.56.0) (2026-10-08)

### ✨ Features

* **agent:** add multiagent coordinator roster ([#310](https://github.com/ippontech/terraform-provider-anthropic/issues/310)) ([2e82f47](https://github.com/ippontech/terraform-provider-anthropic/commit/2e82f47cd2528f213e60967058a2416cba13cb00)), closes [#306](https://github.com/ippontech/terraform-provider-anthropic/issues/306) [#167](https://github.com/ippontech/terraform-provider-anthropic/issues/167) [#309](https://github.com/ippontech/terraform-provider-anthropic/issues/309) [#167](https://github.com/ippontech/terraform-provider-anthropic/issues/167) [#309](https://github.com/ippontech/terraform-provider-anthropic/issues/309)

## [1.55.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.54.1...v1.55.0) (2026-10-08)

### ✨ Features

* **agent:** add model_effort and model_inference_geo ([#309](https://github.com/ippontech/terraform-provider-anthropic/issues/309)) ([07e76c8](https://github.com/ippontech/terraform-provider-anthropic/commit/07e76c8d720def03f4837e8ab73d5cfd9b0ea1c9)), closes [#274](https://github.com/ippontech/terraform-provider-anthropic/issues/274) [#306](https://github.com/ippontech/terraform-provider-anthropic/issues/306)

## [1.54.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.54.0...v1.54.1) (2026-10-01)

### 🐛 Bug Fixes

* post-merge follow-ups on user profiles and memories ([#293](https://github.com/ippontech/terraform-provider-anthropic/issues/293)) ([d4cc203](https://github.com/ippontech/terraform-provider-anthropic/commit/d4cc2039f9a14c5804044a42554d92fe5a7149dd)), closes [#288](https://github.com/ippontech/terraform-provider-anthropic/issues/288) [#289](https://github.com/ippontech/terraform-provider-anthropic/issues/289) [#290](https://github.com/ippontech/terraform-provider-anthropic/issues/290)

## [1.54.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.53.0...v1.54.0) (2026-09-30)

### ✨ Features

* add anthropic_memory and anthropic_memories data sources ([#291](https://github.com/ippontech/terraform-provider-anthropic/issues/291)) ([c6ae816](https://github.com/ippontech/terraform-provider-anthropic/commit/c6ae8164a7d8d69b60b717873733a4690967b918)), closes [#121](https://github.com/ippontech/terraform-provider-anthropic/issues/121) [#122](https://github.com/ippontech/terraform-provider-anthropic/issues/122)

## [1.53.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.52.0...v1.53.0) (2026-09-29)

### ✨ Features

* add anthropic_user_profile and anthropic_user_profiles data sources ([#289](https://github.com/ippontech/terraform-provider-anthropic/issues/289)) ([042bbfd](https://github.com/ippontech/terraform-provider-anthropic/commit/042bbfd4205d3531ee5e57f7ff54757b2a087137)), closes [#118](https://github.com/ippontech/terraform-provider-anthropic/issues/118)

## [1.52.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.51.0...v1.52.0) (2026-09-29)

### ✨ Features

* add anthropic_memory resource ([#290](https://github.com/ippontech/terraform-provider-anthropic/issues/290)) ([eab5dad](https://github.com/ippontech/terraform-provider-anthropic/commit/eab5dad2d157acbfa8bb196258b4723cef3e9f89)), closes [#121](https://github.com/ippontech/terraform-provider-anthropic/issues/121)

## [1.51.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.50.0...v1.51.0) (2026-09-29)

### ✨ Features

* add anthropic_user_profile resource ([#288](https://github.com/ippontech/terraform-provider-anthropic/issues/288)) ([874c658](https://github.com/ippontech/terraform-provider-anthropic/commit/874c65863785fa4f9112d47c2ab4b191b396d9e7)), closes [#117](https://github.com/ippontech/terraform-provider-anthropic/issues/117)

## [1.50.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.49.0...v1.50.0) (2026-09-29)

### ✨ Features

* add anthropic_file resource ([#272](https://github.com/ippontech/terraform-provider-anthropic/issues/272)) ([fa62ab5](https://github.com/ippontech/terraform-provider-anthropic/commit/fa62ab5c1f6d67e088cdb9bf3f24a8d15f2e9a7e)), closes [#86](https://github.com/ippontech/terraform-provider-anthropic/issues/86)

## [1.49.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.48.0...v1.49.0) (2026-09-29)

### ✨ Features

* add anthropic_invite and anthropic_invites data sources ([#271](https://github.com/ippontech/terraform-provider-anthropic/issues/271)) ([11a087b](https://github.com/ippontech/terraform-provider-anthropic/commit/11a087b40784afadcab883f3e15b9bfb77115493)), closes [#83](https://github.com/ippontech/terraform-provider-anthropic/issues/83)

## [1.48.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.47.0...v1.48.0) (2026-09-29)

### ✨ Features

* add anthropic_invite resource ([#270](https://github.com/ippontech/terraform-provider-anthropic/issues/270)) ([7bee6f1](https://github.com/ippontech/terraform-provider-anthropic/commit/7bee6f1fff6d3a42285ccb1ef77ab10b2120f49e)), closes [#58](https://github.com/ippontech/terraform-provider-anthropic/issues/58) [#82](https://github.com/ippontech/terraform-provider-anthropic/issues/82)

## [1.47.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.46.1...v1.47.0) (2026-09-29)

### ✨ Features

* add anthropic_organization_member resource ([#269](https://github.com/ippontech/terraform-provider-anthropic/issues/269)) ([d69d82c](https://github.com/ippontech/terraform-provider-anthropic/commit/d69d82c691831414fde98d64ec5a397039b75288)), closes [#80](https://github.com/ippontech/terraform-provider-anthropic/issues/80) [#58](https://github.com/ippontech/terraform-provider-anthropic/issues/58)

## [1.46.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.46.0...v1.46.1) (2026-09-29)

### 🐛 Bug Fixes

* **ci:** pin conventionalcommits preset to 8.0.0 to fix the semrel job ([#287](https://github.com/ippontech/terraform-provider-anthropic/issues/287)) ([ec06512](https://github.com/ippontech/terraform-provider-anthropic/commit/ec06512698a6a1b0112430c5aaa7f4a3aac68348)), closes [#185](https://github.com/ippontech/terraform-provider-anthropic/issues/185)

### 📚 Documentation

* align the major-version procedure with the rulesets and CI triggers ([#286](https://github.com/ippontech/terraform-provider-anthropic/issues/286)) ([18eedb0](https://github.com/ippontech/terraform-provider-anthropic/commit/18eedb0cb39788f4a72d4fadb2722d78abaaefa3)), closes [#268](https://github.com/ippontech/terraform-provider-anthropic/issues/268)
* document the major-version release strategy and pin semantic-release to main ([#268](https://github.com/ippontech/terraform-provider-anthropic/issues/268)) ([017e703](https://github.com/ippontech/terraform-provider-anthropic/commit/017e703b2f1d0cad02749da5a3a60c0e865906cf)), closes [#187](https://github.com/ippontech/terraform-provider-anthropic/issues/187) [#91](https://github.com/ippontech/terraform-provider-anthropic/issues/91)

## [1.46.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.45.0...v1.46.0) (2026-09-29)

### ✨ Features

* add anthropic_memory_store resource and data sources ([#267](https://github.com/ippontech/terraform-provider-anthropic/issues/267)) ([857218d](https://github.com/ippontech/terraform-provider-anthropic/commit/857218da91a4b18719de87a7ad522007567a1841)), closes [#119](https://github.com/ippontech/terraform-provider-anthropic/issues/119) [#120](https://github.com/ippontech/terraform-provider-anthropic/issues/120)

## [1.45.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.44.0...v1.45.0) (2026-09-29)

### ✨ Features

* add anthropic_deployment resource (scheduled deployments) ([#266](https://github.com/ippontech/terraform-provider-anthropic/issues/266)) ([fe4229e](https://github.com/ippontech/terraform-provider-anthropic/commit/fe4229e51ed724113fcb8e50acceae0b0f79a0f4)), closes [#140](https://github.com/ippontech/terraform-provider-anthropic/issues/140)

## [1.44.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.43.6...v1.44.0) (2026-09-29)

### ✨ Features

* add anthropic_deployment_runs data source ([#261](https://github.com/ippontech/terraform-provider-anthropic/issues/261)) ([1aaa838](https://github.com/ippontech/terraform-provider-anthropic/commit/1aaa8380522ad4e36e71552f21f879263883d81c)), closes [#140](https://github.com/ippontech/terraform-provider-anthropic/issues/140) [#141](https://github.com/ippontech/terraform-provider-anthropic/issues/141) [#141](https://github.com/ippontech/terraform-provider-anthropic/issues/141)

## [1.43.6](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.43.5...v1.43.6) (2026-09-29)

### 📚 Documentation

* move WIF guide to its own Guides subcategory ([#265](https://github.com/ippontech/terraform-provider-anthropic/issues/265)) ([0657650](https://github.com/ippontech/terraform-provider-anthropic/commit/0657650219e1366a4c4899cb22b5e305294ca4e7))

## [1.43.5](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.43.4...v1.43.5) (2026-09-17)

### 🐛 Bug Fixes

* **federation:** read issuer_name back after creating a federation rule ([#253](https://github.com/ippontech/terraform-provider-anthropic/issues/253)) ([7644ea2](https://github.com/ippontech/terraform-provider-anthropic/commit/7644ea290f2868ec327e93479dfc5ed3f5f7fbe0)), closes [#243](https://github.com/ippontech/terraform-provider-anthropic/issues/243) [#238](https://github.com/ippontech/terraform-provider-anthropic/issues/238) [#58](https://github.com/ippontech/terraform-provider-anthropic/issues/58) [#243](https://github.com/ippontech/terraform-provider-anthropic/issues/243)

## [1.43.4](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.43.3...v1.43.4) (2026-09-17)

### 🐛 Bug Fixes

* **deps:** update module github.com/hashicorp/terraform-plugin-log to v0.11.0 ([#190](https://github.com/ippontech/terraform-provider-anthropic/issues/190)) ([05329bf](https://github.com/ippontech/terraform-provider-anthropic/commit/05329bfa3d079b0da6a04f30d468827a6a29e48b))

## [1.43.3](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.43.2...v1.43.3) (2026-09-17)

### 🐛 Bug Fixes

* **wif:** unify data-source state mapping with the resources and deduplicate the test helpers ([#245](https://github.com/ippontech/terraform-provider-anthropic/issues/245)) ([29533b8](https://github.com/ippontech/terraform-provider-anthropic/commit/29533b80199d4be47f71ead699d2b96907b22b06)), closes [#239](https://github.com/ippontech/terraform-provider-anthropic/issues/239) [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137) [#244](https://github.com/ippontech/terraform-provider-anthropic/issues/244)

## [1.43.2](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.43.1...v1.43.2) (2026-09-17)

### 🐛 Bug Fixes

* **wif:** probe read-after-write staleness and add bounded waits where measured ([#244](https://github.com/ippontech/terraform-provider-anthropic/issues/244)) ([da611e6](https://github.com/ippontech/terraform-provider-anthropic/commit/da611e627b9f25049fed279ada8f640325779faa)), closes [#238](https://github.com/ippontech/terraform-provider-anthropic/issues/238) [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137) [#58](https://github.com/ippontech/terraform-provider-anthropic/issues/58)

## [1.43.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.43.0...v1.43.1) (2026-09-16)

### 📚 Documentation

* **wif:** add a "bootstrap Workload Identity Federation" guide ([#242](https://github.com/ippontech/terraform-provider-anthropic/issues/242)) ([aadaf5d](https://github.com/ippontech/terraform-provider-anthropic/commit/aadaf5daeacbbc8d53e72400ddd12b5b605f4e7c)), closes [#240](https://github.com/ippontech/terraform-provider-anthropic/issues/240) [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137)

## [1.43.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.42.0...v1.43.0) (2026-09-07)

### ✨ Features

* **federation:** add anthropic_federation_rule_workspaces data source ([#218](https://github.com/ippontech/terraform-provider-anthropic/issues/218)) ([008bcc8](https://github.com/ippontech/terraform-provider-anthropic/commit/008bcc8345809dfbba4531adfd9d18a4267d2d4f)), closes [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137) [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137) [215/#217](https://github.com/215/terraform-provider-anthropic/issues/217)

## [1.42.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.41.0...v1.42.0) (2026-09-07)

### ✨ Features

* **federation:** add anthropic_federation_rule data source ([#219](https://github.com/ippontech/terraform-provider-anthropic/issues/219)) ([aeb1fbf](https://github.com/ippontech/terraform-provider-anthropic/commit/aeb1fbf9800d713dc9e2de85152c8cc2cdda58d8)), closes [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137)

## [1.41.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.40.0...v1.41.0) (2026-09-07)

### ✨ Features

* **federation:** add anthropic_federation_issuer data source ([#225](https://github.com/ippontech/terraform-provider-anthropic/issues/225)) ([365b666](https://github.com/ippontech/terraform-provider-anthropic/commit/365b666c2d43f3e855a3fed68af7029023e6c309)), closes [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137) [#214](https://github.com/ippontech/terraform-provider-anthropic/issues/214) [#220](https://github.com/ippontech/terraform-provider-anthropic/issues/220)

## [1.40.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.39.0...v1.40.0) (2026-09-07)

### ✨ Features

* **federation:** add anthropic_federation_rules data source ([#223](https://github.com/ippontech/terraform-provider-anthropic/issues/223)) ([9bab5ba](https://github.com/ippontech/terraform-provider-anthropic/commit/9bab5bae33c0a43e041357d354e22f98ee84ba5b)), closes [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137)

## [1.39.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.38.0...v1.39.0) (2026-09-07)

### ✨ Features

* **federation:** add anthropic_federation_issuers data source ([#220](https://github.com/ippontech/terraform-provider-anthropic/issues/220)) ([d9976ea](https://github.com/ippontech/terraform-provider-anthropic/commit/d9976eac379d4a7b117f43d75910daec0acc3c87)), closes [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137) [#214](https://github.com/ippontech/terraform-provider-anthropic/issues/214)

## [1.38.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.37.0...v1.38.0) (2026-09-07)

### ✨ Features

* **serviceaccounts:** add anthropic_service_account_workspaces data source ([#221](https://github.com/ippontech/terraform-provider-anthropic/issues/221)) ([8011de8](https://github.com/ippontech/terraform-provider-anthropic/commit/8011de8185eafef86addfe81686da37fc4f45ebe)), closes [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137) [213/#216](https://github.com/213/terraform-provider-anthropic/issues/216)

## [1.37.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.36.0...v1.37.0) (2026-09-07)

### ✨ Features

* **serviceaccounts:** add anthropic_service_account data source ([#224](https://github.com/ippontech/terraform-provider-anthropic/issues/224)) ([45f3194](https://github.com/ippontech/terraform-provider-anthropic/commit/45f319455919bb7b9cc3201c6eb472724566060e)), closes [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137) [#222](https://github.com/ippontech/terraform-provider-anthropic/issues/222) [#213](https://github.com/ippontech/terraform-provider-anthropic/issues/213)

## [1.36.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.35.1...v1.36.0) (2026-09-07)

### ✨ Features

* **serviceaccounts:** add anthropic_service_accounts data source ([#222](https://github.com/ippontech/terraform-provider-anthropic/issues/222)) ([00d53b8](https://github.com/ippontech/terraform-provider-anthropic/commit/00d53b8774df521570c707cd9a9104d6ed4101dd)), closes [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137) [#213](https://github.com/ippontech/terraform-provider-anthropic/issues/213)

## [1.35.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.35.0...v1.35.1) (2026-09-07)

### 📚 Documentation

* strip terraform blocks from registry example snippets ([#232](https://github.com/ippontech/terraform-provider-anthropic/issues/232)) ([f68b043](https://github.com/ippontech/terraform-provider-anthropic/commit/f68b043bc031ea4a1e2adf49bc9e99e1a0548d89)), closes [#225](https://github.com/ippontech/terraform-provider-anthropic/issues/225)

## [1.35.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.34.0...v1.35.0) (2026-09-07)

### ✨ Features

* **federation:** add anthropic_federation_rule_workspace resource ([#217](https://github.com/ippontech/terraform-provider-anthropic/issues/217)) ([e7cab48](https://github.com/ippontech/terraform-provider-anthropic/commit/e7cab481b76740b485c214e6b770378b74c36112)), closes [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137) [215/#213](https://github.com/215/terraform-provider-anthropic/issues/213) [#215](https://github.com/ippontech/terraform-provider-anthropic/issues/215)

## [1.34.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.33.0...v1.34.0) (2026-09-07)

### ✨ Features

* **serviceaccounts:** add anthropic_service_account_workspace resource ([#216](https://github.com/ippontech/terraform-provider-anthropic/issues/216)) ([5883ebb](https://github.com/ippontech/terraform-provider-anthropic/commit/5883ebba0d464f4c1bb54d7b432dfab9b0415ce1)), closes [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137) [#213](https://github.com/ippontech/terraform-provider-anthropic/issues/213) [#213](https://github.com/ippontech/terraform-provider-anthropic/issues/213)

## [1.33.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.32.0...v1.33.0) (2026-09-07)

### ✨ Features

* **federation:** add anthropic_federation_rule resource ([#215](https://github.com/ippontech/terraform-provider-anthropic/issues/215)) ([b747b1f](https://github.com/ippontech/terraform-provider-anthropic/commit/b747b1f86ce56250e53ca1bcceee3d05d045c8c5)), closes [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137)

## [1.32.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.31.1...v1.32.0) (2026-09-07)

### ✨ Features

* **federation:** add anthropic_federation_issuer resource ([#214](https://github.com/ippontech/terraform-provider-anthropic/issues/214)) ([9cdc7f1](https://github.com/ippontech/terraform-provider-anthropic/commit/9cdc7f15a72dee2a9335eb915a93aba6cd016435)), closes [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137) [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137)

## [1.31.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.31.0...v1.31.1) (2026-09-07)

### 🐛 Bug Fixes

* **serviceaccounts:** make the service_account native test offline ([#230](https://github.com/ippontech/terraform-provider-anthropic/issues/230)) ([d9cb34f](https://github.com/ippontech/terraform-provider-anthropic/commit/d9cb34f536cb2b2f7b05922121ea8b2412df3c36)), closes [#213](https://github.com/ippontech/terraform-provider-anthropic/issues/213) [#224](https://github.com/ippontech/terraform-provider-anthropic/issues/224) [#200](https://github.com/ippontech/terraform-provider-anthropic/issues/200)

## [1.31.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.30.1...v1.31.0) (2026-09-07)

### ✨ Features

* **serviceaccounts:** add anthropic_service_account resource ([#213](https://github.com/ippontech/terraform-provider-anthropic/issues/213)) ([fdfd367](https://github.com/ippontech/terraform-provider-anthropic/commit/fdfd36744765d326c1cdc08b3e1e80f3bb6000c9)), closes [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137) [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137)

## [1.30.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.30.0...v1.30.1) (2026-09-04)

### 🐛 Bug Fixes

* **vaults:** poll destroy/archive checks past the API staleness window ([#199](https://github.com/ippontech/terraform-provider-anthropic/issues/199)) ([4c8b2a8](https://github.com/ippontech/terraform-provider-anthropic/commit/4c8b2a8ae88563f79fd8349783c86c6afc9cecda)), closes [#193](https://github.com/ippontech/terraform-provider-anthropic/issues/193)

## [1.30.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.29.1...v1.30.0) (2026-09-01)

### ✨ Features

* **provider:** support org:admin OAuth bearer token auth ([#195](https://github.com/ippontech/terraform-provider-anthropic/issues/195)) ([fc05035](https://github.com/ippontech/terraform-provider-anthropic/commit/fc0503505ee95a6a2f3659a3043c93c50dc1cb2e)), closes [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137) [#187](https://github.com/ippontech/terraform-provider-anthropic/issues/187) [#192](https://github.com/ippontech/terraform-provider-anthropic/issues/192) [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137) [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137) [#186](https://github.com/ippontech/terraform-provider-anthropic/issues/186)

## [1.29.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.29.0...v1.29.1) (2026-09-01)

### 🐛 Bug Fixes

* **vaults:** wait for an update to become visible before returning ([#193](https://github.com/ippontech/terraform-provider-anthropic/issues/193)) ([23fdbb0](https://github.com/ippontech/terraform-provider-anthropic/commit/23fdbb0409e60b9b0ef3c5e6837f3f45df55d2c4)), closes [#188](https://github.com/ippontech/terraform-provider-anthropic/issues/188)

## [1.29.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.28.2...v1.29.0) (2026-09-01)

### ✨ Features

* **admin:** add retry and backoff to the Admin API client ([#188](https://github.com/ippontech/terraform-provider-anthropic/issues/188)) ([c3261a8](https://github.com/ippontech/terraform-provider-anthropic/commit/c3261a8bd09712341669ef912d05b5c836bc78ea)), closes [#186](https://github.com/ippontech/terraform-provider-anthropic/issues/186) [#137](https://github.com/ippontech/terraform-provider-anthropic/issues/137)

## [1.28.2](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.28.1...v1.28.2) (2026-09-01)

### 🐛 Bug Fixes

* **renovate:** drop the schedule so the Mend app can act ([#182](https://github.com/ippontech/terraform-provider-anthropic/issues/182)) ([a63d122](https://github.com/ippontech/terraform-provider-anthropic/commit/a63d122424bad01b702442932733c488804a8ef8)), closes [175/#177](https://github.com/175/terraform-provider-anthropic/issues/177) [#176](https://github.com/ippontech/terraform-provider-anthropic/issues/176) [#177](https://github.com/ippontech/terraform-provider-anthropic/issues/177) [#166](https://github.com/ippontech/terraform-provider-anthropic/issues/166) [#169](https://github.com/ippontech/terraform-provider-anthropic/issues/169)

## [1.28.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.28.0...v1.28.1) (2026-07-20)

### 🐛 Bug Fixes

* **deps:** update module github.com/anthropics/anthropic-sdk-go to v1.58.0 ([#162](https://github.com/ippontech/terraform-provider-anthropic/issues/162)) ([79fe796](https://github.com/ippontech/terraform-provider-anthropic/commit/79fe7961759323125cabaa2cc0ec848f4084326e))

## [1.28.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.27.0...v1.28.0) (2026-06-29)

### ✨ Features

* **organizations:** add anthropic_organization_member and anthropic_organization_members data sources ([#156](https://github.com/ippontech/terraform-provider-anthropic/issues/156)) ([f567984](https://github.com/ippontech/terraform-provider-anthropic/commit/f567984e5a803454dda03559ddefeb723f93d7ac)), closes [#81](https://github.com/ippontech/terraform-provider-anthropic/issues/81)

## [1.27.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.26.0...v1.27.0) (2026-06-29)

### ✨ Features

* add anthropic_vault and anthropic_vault_credential resources ([#151](https://github.com/ippontech/terraform-provider-anthropic/issues/151)) ([2091374](https://github.com/ippontech/terraform-provider-anthropic/commit/209137405c7e598f49d72be704dc306d12ff5b3b)), closes [#88](https://github.com/ippontech/terraform-provider-anthropic/issues/88) [#89](https://github.com/ippontech/terraform-provider-anthropic/issues/89) [#58](https://github.com/ippontech/terraform-provider-anthropic/issues/58)

## [1.26.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.25.4...v1.26.0) (2026-06-29)

### ✨ Features

* **organizations:** add anthropic_organization data source ([#152](https://github.com/ippontech/terraform-provider-anthropic/issues/152)) ([344b62e](https://github.com/ippontech/terraform-provider-anthropic/commit/344b62e104506bde0a5d5cddfb9866031f283933))

## [1.25.4](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.25.3...v1.25.4) (2026-06-23)

### 🐛 Bug Fixes

* **agents:** use jsontypes.Normalized for custom_tool input_schema ([#150](https://github.com/ippontech/terraform-provider-anthropic/issues/150)) ([9f7ef38](https://github.com/ippontech/terraform-provider-anthropic/commit/9f7ef384924b7cd339d26ecffd826c1fb62d3408)), closes [#133](https://github.com/ippontech/terraform-provider-anthropic/issues/133)

## [1.25.3](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.25.2...v1.25.3) (2026-06-23)

### 🐛 Bug Fixes

* **deps:** update go dependencies ([#133](https://github.com/ippontech/terraform-provider-anthropic/issues/133)) ([4fe8c7e](https://github.com/ippontech/terraform-provider-anthropic/commit/4fe8c7e2313c4c94a22e216292d7fbfe496f1c13))

## [1.25.2](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.25.1...v1.25.2) (2026-06-19)

### 📚 Documentation

* clarify commit signing is optional for contributors ([#138](https://github.com/ippontech/terraform-provider-anthropic/issues/138)) ([28f82ca](https://github.com/ippontech/terraform-provider-anthropic/commit/28f82caeaafc6ac44aaeec1b7f7ed73d9a36f837))

## [1.25.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.25.0...v1.25.1) (2026-06-18)

### 🐛 Bug Fixes

* **skills:** preserve nested subdirectories in bundle uploads ([#136](https://github.com/ippontech/terraform-provider-anthropic/issues/136)) ([38b4a8f](https://github.com/ippontech/terraform-provider-anthropic/commit/38b4a8f2754d94b79d3b452a018cbfc2b0978c63))

## [1.25.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.24.0...v1.25.0) (2026-05-27)

### ✨ Features

* **apikeys:** add anthropic_api_key and anthropic_api_keys data sources ([#131](https://github.com/ippontech/terraform-provider-anthropic/issues/131)) ([243feca](https://github.com/ippontech/terraform-provider-anthropic/commit/243fecafee7585d1aca08745559aa3a1461d9313))

## [1.24.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.23.1...v1.24.0) (2026-05-27)

### ✨ Features

* **apikeys:** add anthropic_api_key resource (update + delete + import only) ([#130](https://github.com/ippontech/terraform-provider-anthropic/issues/130)) ([56fc711](https://github.com/ippontech/terraform-provider-anthropic/commit/56fc71129d35120148039d8a4225df4a904aaee7))

## [1.23.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.23.0...v1.23.1) (2026-05-27)

### 📚 Documentation

* standardize API/Auth/Beta header/Cost block across all resource and data source docs ([#127](https://github.com/ippontech/terraform-provider-anthropic/issues/127)) ([b5c0571](https://github.com/ippontech/terraform-provider-anthropic/commit/b5c0571e2475d78699de26f858397dec5417ec1d)), closes [#78](https://github.com/ippontech/terraform-provider-anthropic/issues/78)

## [1.23.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.22.0...v1.23.0) (2026-05-13)

### ✨ Features

* **environments:** add archive_on_destroy to anthropic_environment resource ([#124](https://github.com/ippontech/terraform-provider-anthropic/issues/124)) ([10dfe43](https://github.com/ippontech/terraform-provider-anthropic/commit/10dfe439c3b54077b047285492c917158b2e221e)), closes [#73](https://github.com/ippontech/terraform-provider-anthropic/issues/73) [#123](https://github.com/ippontech/terraform-provider-anthropic/issues/123)

## [1.22.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.21.0...v1.22.0) (2026-05-06)

### ✨ Features

* **workspaces:** add anthropic_workspace_rate_limits data source ([#110](https://github.com/ippontech/terraform-provider-anthropic/issues/110)) ([c3db0cc](https://github.com/ippontech/terraform-provider-anthropic/commit/c3db0cc1e47255377e2073052e1f2b21f280601a))

## [1.21.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.20.1...v1.21.0) (2026-05-06)

### ✨ Features

* **workspaces:** add anthropic_workspace_member resource ([#109](https://github.com/ippontech/terraform-provider-anthropic/issues/109)) ([86b57a2](https://github.com/ippontech/terraform-provider-anthropic/commit/86b57a2b7274d6d2985c86c4c90614984e1d222f)), closes [#54](https://github.com/ippontech/terraform-provider-anthropic/issues/54) [#58](https://github.com/ippontech/terraform-provider-anthropic/issues/58)

## [1.20.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.20.0...v1.20.1) (2026-05-06)

### ♻️ Refactoring

* **workspaces:** clean up example folder names and deduplicate test helpers ([#114](https://github.com/ippontech/terraform-provider-anthropic/issues/114)) ([ccdd78c](https://github.com/ippontech/terraform-provider-anthropic/commit/ccdd78c75e15808cca2206c881c8991cec8ecb38))

## [1.20.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.19.0...v1.20.0) (2026-05-06)

### ✨ Features

* **workspaces:** add anthropic_workspace_members data source ([#108](https://github.com/ippontech/terraform-provider-anthropic/issues/108)) ([5d2312b](https://github.com/ippontech/terraform-provider-anthropic/commit/5d2312b12658ecf856da941f4d36761b9fb34f50)), closes [#56](https://github.com/ippontech/terraform-provider-anthropic/issues/56)

## [1.19.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.18.1...v1.19.0) (2026-05-06)

### ✨ Features

* **workspaces:** add anthropic_workspace_member data source ([#107](https://github.com/ippontech/terraform-provider-anthropic/issues/107)) ([f07e5ac](https://github.com/ippontech/terraform-provider-anthropic/commit/f07e5ac3f367459d14bd70cfb9db453cdf26e09b)), closes [#113](https://github.com/ippontech/terraform-provider-anthropic/issues/113) [#58](https://github.com/ippontech/terraform-provider-anthropic/issues/58) [#55](https://github.com/ippontech/terraform-provider-anthropic/issues/55) [#113](https://github.com/ippontech/terraform-provider-anthropic/issues/113) [#113](https://github.com/ippontech/terraform-provider-anthropic/issues/113)

## [1.18.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.18.0...v1.18.1) (2026-05-05)

### 🐛 Bug Fixes

* **tests:** remove unevaluable asserts from workspace data source plan test ([#112](https://github.com/ippontech/terraform-provider-anthropic/issues/112)) ([aa9e2b6](https://github.com/ippontech/terraform-provider-anthropic/commit/aa9e2b6504b261bc9787e0595db0d39a5d935b23))

## [1.18.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.17.0...v1.18.0) (2026-05-05)

### ✨ Features

* **workspaces:** add anthropic_workspace data source ([#105](https://github.com/ippontech/terraform-provider-anthropic/issues/105)) ([ad1d584](https://github.com/ippontech/terraform-provider-anthropic/commit/ad1d584cdc13c7481c54bb11c0c55d479a937c89)), closes [#52](https://github.com/ippontech/terraform-provider-anthropic/issues/52)

## [1.17.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.16.2...v1.17.0) (2026-05-05)

### ✨ Features

* **workspaces:** add anthropic_workspaces data source ([#106](https://github.com/ippontech/terraform-provider-anthropic/issues/106)) ([0256b08](https://github.com/ippontech/terraform-provider-anthropic/commit/0256b082fe58aaf69428b92ab438e150eb25592e))

## [1.16.2](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.16.1...v1.16.2) (2026-05-05)

### ♻️ Refactoring

* reorganize resources and data sources by service ([#104](https://github.com/ippontech/terraform-provider-anthropic/issues/104)) ([43f3da2](https://github.com/ippontech/terraform-provider-anthropic/commit/43f3da25d6bf7ce74389ac312f94a1cf6bd4167f))

## [1.16.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.16.0...v1.16.1) (2026-05-05)

### ♻️ Refactoring

* **docs:** rename subcategory "Agents" to "Managed Agents" ([#103](https://github.com/ippontech/terraform-provider-anthropic/issues/103)) ([44dbe1e](https://github.com/ippontech/terraform-provider-anthropic/commit/44dbe1e8eb948ddc9c72444776367c8f24315819)), closes [#90](https://github.com/ippontech/terraform-provider-anthropic/issues/90)

## [1.16.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.15.0...v1.16.0) (2026-05-04)

### ✨ Features

* add anthropic_environments data source ([#72](https://github.com/ippontech/terraform-provider-anthropic/issues/72)) ([3b6b452](https://github.com/ippontech/terraform-provider-anthropic/commit/3b6b452ffb88ed68d637473697b087d12e4d91ab)), closes [#68](https://github.com/ippontech/terraform-provider-anthropic/issues/68)

## [1.15.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.14.3...v1.15.0) (2026-05-04)

### ✨ Features

* add anthropic_environment data source ([#71](https://github.com/ippontech/terraform-provider-anthropic/issues/71)) ([aad7b7e](https://github.com/ippontech/terraform-provider-anthropic/commit/aad7b7e3fbb0bfaf87067acb2331cc9d59a6f4c9)), closes [#67](https://github.com/ippontech/terraform-provider-anthropic/issues/67)

## [1.14.3](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.14.2...v1.14.3) (2026-05-04)

### ♻️ Refactoring

* **retry:** extract multipart upload retry into internal/retry ([#99](https://github.com/ippontech/terraform-provider-anthropic/issues/99)) ([324a3f2](https://github.com/ippontech/terraform-provider-anthropic/commit/324a3f27cf7ca94b8da5a86dcd4a466b5e56d41e))

## [1.14.2](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.14.1...v1.14.2) (2026-05-04)

### 🐛 Bug Fixes

* **environment:** add plan modifiers to resolve acc test failures ([#98](https://github.com/ippontech/terraform-provider-anthropic/issues/98)) ([24312d7](https://github.com/ippontech/terraform-provider-anthropic/commit/24312d7f3fda0792c29679b0e7a0821575fb1bc9))

## [1.14.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.14.0...v1.14.1) (2026-05-04)

### ♻️ Refactoring

* make API keys optional, extract providerErrors helpers, and improve Claude config ([#96](https://github.com/ippontech/terraform-provider-anthropic/issues/96)) ([54332be](https://github.com/ippontech/terraform-provider-anthropic/commit/54332be90daa06fed69faf0ee674a73025bdac1b))

## [1.14.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.13.5...v1.14.0) (2026-05-04)

### ✨ Features

* add anthropic_environment resource ([#70](https://github.com/ippontech/terraform-provider-anthropic/issues/70)) ([af4690c](https://github.com/ippontech/terraform-provider-anthropic/commit/af4690c2dbd9e190fc3201e1321e83a4a7235be1)), closes [#66](https://github.com/ippontech/terraform-provider-anthropic/issues/66)

## [1.13.5](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.13.4...v1.13.5) (2026-04-28)

### 🐛 Bug Fixes

* delete skill versions before deleting skill, fix import state ([#65](https://github.com/ippontech/terraform-provider-anthropic/issues/65)) ([bf8992d](https://github.com/ippontech/terraform-provider-anthropic/commit/bf8992dbfd4ba52fa63ada183c6b6593cb52bb97))

## [1.13.4](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.13.3...v1.13.4) (2026-04-27)

### 🐛 Bug Fixes

* align SKILL.md name field with parent directory name ([#64](https://github.com/ippontech/terraform-provider-anthropic/issues/64)) ([a9f28a8](https://github.com/ippontech/terraform-provider-anthropic/commit/a9f28a8b07529c5d7668e0a6a3f9ae1696f50b75))

## [1.13.3](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.13.2...v1.13.3) (2026-04-27)

### 🐛 Bug Fixes

* add YAML frontmatter to SKILL.md example and test files ([#63](https://github.com/ippontech/terraform-provider-anthropic/issues/63)) ([f1fdce0](https://github.com/ippontech/terraform-provider-anthropic/commit/f1fdce0456a99a8bb058bc09c4f1ce671c90e1bf))

## [1.13.2](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.13.1...v1.13.2) (2026-04-25)

### 🐛 Bug Fixes

* prefix skill file uploads with parent directory name ([#60](https://github.com/ippontech/terraform-provider-anthropic/issues/60)) ([0405f4c](https://github.com/ippontech/terraform-provider-anthropic/commit/0405f4c2f294fbb2999bea59875b6df6a47a75ec))

## [1.13.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.13.0...v1.13.1) (2026-04-25)

### 🐛 Bug Fixes

* **deps:** update go dependencies ([#17](https://github.com/ippontech/terraform-provider-anthropic/issues/17)) ([eae37c1](https://github.com/ippontech/terraform-provider-anthropic/commit/eae37c15bc14ae110f829c40c051fb1cd15fe42f))

## [1.13.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.12.0...v1.13.0) (2026-04-25)

### ✨ Features

* add anthropic_workspace resource ([#59](https://github.com/ippontech/terraform-provider-anthropic/issues/59)) ([cc948fc](https://github.com/ippontech/terraform-provider-anthropic/commit/cc948fc60ab4b7833d0299534ae6515f979010ae)), closes [#58](https://github.com/ippontech/terraform-provider-anthropic/issues/58)

## [1.12.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.11.0...v1.12.0) (2026-04-22)

### ✨ Features

* add anthropic_skill_version data source ([#48](https://github.com/ippontech/terraform-provider-anthropic/issues/48)) ([b861b97](https://github.com/ippontech/terraform-provider-anthropic/commit/b861b976ef67bef84fa55d7b43edccb4f6175e9d)), closes [#46](https://github.com/ippontech/terraform-provider-anthropic/issues/46) [#36](https://github.com/ippontech/terraform-provider-anthropic/issues/36)

## [1.11.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.10.0...v1.11.0) (2026-04-22)

### ✨ Features

* add anthropic_skill_versions data source ([#47](https://github.com/ippontech/terraform-provider-anthropic/issues/47)) ([dea5026](https://github.com/ippontech/terraform-provider-anthropic/commit/dea50261f5dd736774b54a5ebcf9da82c5b9c207)), closes [#46](https://github.com/ippontech/terraform-provider-anthropic/issues/46) [#37](https://github.com/ippontech/terraform-provider-anthropic/issues/37)

## [1.10.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.9.0...v1.10.0) (2026-04-22)

### ✨ Features

* implement anthropic_skills data source ([#45](https://github.com/ippontech/terraform-provider-anthropic/issues/45)) ([4543f19](https://github.com/ippontech/terraform-provider-anthropic/commit/4543f199373a65980b7d7368d8c6fb51ccf9c0a9)), closes [#43](https://github.com/ippontech/terraform-provider-anthropic/issues/43)

## [1.9.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.8.0...v1.9.0) (2026-04-22)

### ✨ Features

* implement anthropic_skill_version resource ([#46](https://github.com/ippontech/terraform-provider-anthropic/issues/46)) ([6ad3980](https://github.com/ippontech/terraform-provider-anthropic/commit/6ad39802ecf113568f27b6c0f87db0755d840cf1)), closes [#43](https://github.com/ippontech/terraform-provider-anthropic/issues/43)

## [1.8.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.7.0...v1.8.0) (2026-04-22)

### ✨ Features

* implement anthropic_skill data source ([#44](https://github.com/ippontech/terraform-provider-anthropic/issues/44)) ([73a85d3](https://github.com/ippontech/terraform-provider-anthropic/commit/73a85d3b91ce1de9c7f291970b0ed0380a9dea02)), closes [#43](https://github.com/ippontech/terraform-provider-anthropic/issues/43)

## [1.7.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.6.2...v1.7.0) (2026-04-22)

### ✨ Features

* implement anthropic_skill resource ([#43](https://github.com/ippontech/terraform-provider-anthropic/issues/43)) ([ec6c9d5](https://github.com/ippontech/terraform-provider-anthropic/commit/ec6c9d59ce7774853758c2234f06ec384d5bfa8a))

## [1.6.2](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.6.1...v1.6.2) (2026-04-20)

### 📚 Documentation

* add Agents subcategory, enforce template convention, ignore worktrees ([#31](https://github.com/ippontech/terraform-provider-anthropic/issues/31)) ([a77c683](https://github.com/ippontech/terraform-provider-anthropic/commit/a77c6838d59ea504bbedf94a7936a83ad4a46a5f))

## [1.6.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.6.0...v1.6.1) (2026-04-20)

### 🐛 Bug Fixes

* pre-install Terraform in testacc job to bypass expired GPG key ([#30](https://github.com/ippontech/terraform-provider-anthropic/issues/30)) ([1aac9de](https://github.com/ippontech/terraform-provider-anthropic/commit/1aac9de704bc5bb6a8d952fba2d6deff18282f71))

## [1.6.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.5.0...v1.6.0) (2026-04-20)

### ✨ Features

* add anthropic_agents data source ([#29](https://github.com/ippontech/terraform-provider-anthropic/issues/29)) ([9a58c38](https://github.com/ippontech/terraform-provider-anthropic/commit/9a58c384099800d259f76087dc8ab8dba3ec2966)), closes [#27](https://github.com/ippontech/terraform-provider-anthropic/issues/27)

## [1.5.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.4.3...v1.5.0) (2026-04-20)

### ✨ Features

* add anthropic_agent data source ([#28](https://github.com/ippontech/terraform-provider-anthropic/issues/28)) ([b53b638](https://github.com/ippontech/terraform-provider-anthropic/commit/b53b638a56a280bb8090b51df86ea2297e00a912))

## [1.4.3](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.4.2...v1.4.3) (2026-04-20)

### 🐛 Bug Fixes

* remove Stop hook to prevent vibe-kanban infinite loop ([#25](https://github.com/ippontech/terraform-provider-anthropic/issues/25)) ([da4bb99](https://github.com/ippontech/terraform-provider-anthropic/commit/da4bb99385bdd49f8487db798d23f6bc7d70909b))

## [1.4.2](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.4.1...v1.4.2) (2026-04-20)

### 📚 Documentation

* add make default reminder after feature/bug fix implementation ([#24](https://github.com/ippontech/terraform-provider-anthropic/issues/24)) ([5f4275e](https://github.com/ippontech/terraform-provider-anthropic/commit/5f4275ef8c99128f6929cb871cc31647627272c1))

## [1.4.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.4.0...v1.4.1) (2026-04-20)

### 📚 Documentation

* enrich CLAUDE.md with architecture-first layout and Terraform tests ([#23](https://github.com/ippontech/terraform-provider-anthropic/issues/23)) ([ea62cc2](https://github.com/ippontech/terraform-provider-anthropic/commit/ea62cc2d588b3d8f04f21c0d5405bc9770b2ec84))

## [1.4.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.3.0...v1.4.0) (2026-04-15)

### ✨ Features

* add anthropic_agent resource for Managed Agents ([#19](https://github.com/ippontech/terraform-provider-anthropic/issues/19)) ([f57ec94](https://github.com/ippontech/terraform-provider-anthropic/commit/f57ec94ae60db301058c5613b9713847d27687d3))

## [1.3.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.2.0...v1.3.0) (2026-04-15)

### ✨ Features

* add anthropic_model data source ([#10](https://github.com/ippontech/terraform-provider-anthropic/issues/10)) ([5fe9723](https://github.com/ippontech/terraform-provider-anthropic/commit/5fe9723cae93e4c5e394ef4f9061b1b686f0a5d3))

## [1.2.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.1.1...v1.2.0) (2026-04-13)

### ✨ Features

* add anthropic_count_tokens data source ([#8](https://github.com/ippontech/terraform-provider-anthropic/issues/8)) ([790b7a2](https://github.com/ippontech/terraform-provider-anthropic/commit/790b7a2ff376bc20def47dfcc3ee9df12859683d))

## [1.1.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.1.0...v1.1.1) (2026-04-13)

### 🐛 Bug Fixes

* commit missing generated docs from [#6](https://github.com/ippontech/terraform-provider-anthropic/issues/6) ([#7](https://github.com/ippontech/terraform-provider-anthropic/issues/7)) ([2ff0843](https://github.com/ippontech/terraform-provider-anthropic/commit/2ff08430434c381a219e52fa9f3b23d78bb1743b))

## [1.1.0](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.0.1...v1.1.0) (2026-04-13)

### ✨ Features

* add anthropic_message resource ([#6](https://github.com/ippontech/terraform-provider-anthropic/issues/6)) ([1563330](https://github.com/ippontech/terraform-provider-anthropic/commit/1563330277ba73a124ff6f1460cf3150d69bdbd0))

## [1.0.1](https://github.com/ippontech/terraform-provider-anthropic/compare/v1.0.0...v1.0.1) (2026-04-13)

### 🐛 Bug Fixes

* update registry address and add Terraform tests on examples ([#5](https://github.com/ippontech/terraform-provider-anthropic/issues/5)) ([b48790d](https://github.com/ippontech/terraform-provider-anthropic/commit/b48790d5fb9b21387a399882b164e61a0f34fc21))

## 1.0.0 (2026-04-10)

### ✨ Features

* add anthropic_models datasource ([#3](https://github.com/ippontech/terraform-provider-anthropic/issues/3)) ([b7d3876](https://github.com/ippontech/terraform-provider-anthropic/commit/b7d3876b3c82c3bb5768cf595b1dd45983b60e90))
* initialize Anthropic Terraform provider ([#1](https://github.com/ippontech/terraform-provider-anthropic/issues/1)) ([b26c8f0](https://github.com/ippontech/terraform-provider-anthropic/commit/b26c8f0c4f82fde987fe8d97c01d367e994f2df3))
