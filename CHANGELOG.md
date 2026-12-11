# Changelog

## [0.3.0](https://github.com/DolganoffVLD/ai-for-developers-project-387/compare/v0.2.0...v0.3.0) (2026-12-11)


### Новое

* **booking:** добавить комментарий гостя для владельца ([#32](https://github.com/DolganoffVLD/ai-for-developers-project-387/issues/32)) ([161732b](https://github.com/DolganoffVLD/ai-for-developers-project-387/commit/161732b361f1aec94a6a182aea7cee42a561d15f))


### Исправления

* **agent:** вынести проверки до модели в отдельное задание guard ([#50](https://github.com/DolganoffVLD/ai-for-developers-project-387/issues/50)) ([0547985](https://github.com/DolganoffVLD/ai-for-developers-project-387/commit/05479852ebbc46b4f6b0100193e72d84ff0dab30)), closes [#43](https://github.com/DolganoffVLD/ai-for-developers-project-387/issues/43)
* **agent:** оставлять агента в Actions на ветке action ([#7](https://github.com/DolganoffVLD/ai-for-developers-project-387/issues/7)) ([1527a03](https://github.com/DolganoffVLD/ai-for-developers-project-387/commit/1527a039a8ee5750929186f4838cf01906db9923)), closes [#6](https://github.com/DolganoffVLD/ai-for-developers-project-387/issues/6)
* **deps:** обновить Go до 1.27.5 из-за уязвимостей стандартной библиотеки ([#48](https://github.com/DolganoffVLD/ai-for-developers-project-387/issues/48)) ([20cadd6](https://github.com/DolganoffVLD/ai-for-developers-project-387/commit/20cadd670ce13a8f95727695c234e2f2fd4cbd24)), closes [#47](https://github.com/DolganoffVLD/ai-for-developers-project-387/issues/47)
* **review:** запускать авторевью через OpenCode CLI на PR агента ([#34](https://github.com/DolganoffVLD/ai-for-developers-project-387/issues/34)) ([4b3f9de](https://github.com/DolganoffVLD/ai-for-developers-project-387/commit/4b3f9ded1a48ff0c1996b8fbe4a02d766a5a8a7e))
* **seo:** добавить meta description на страницу приложения ([#40](https://github.com/DolganoffVLD/ai-for-developers-project-387/issues/40)) ([a2a4c64](https://github.com/DolganoffVLD/ai-for-developers-project-387/commit/a2a4c64b3eb7804c30b86be03a8473d745c28442)), closes [#38](https://github.com/DolganoffVLD/ai-for-developers-project-387/issues/38)

## [0.2.0](https://github.com/DolganoffVLD/ai-for-developers-project-386/compare/v0.1.0...v0.2.0) (2026-12-03)


### Новое

* **frontend:** добавить иконку страницы ([#71](https://github.com/DolganoffVLD/ai-for-developers-project-386/issues/71)) ([9114eb2](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/9114eb291376e1abec2bbf33a5eb269c1f078fb0))

## 0.1.0 (2026-12-03)


### Новое

* **api:** обращаться к API через SDK, сгенерированный hey-api ([1da9613](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/1da96136e4427efb870cd9d8dd989e1ca084a6b8)), closes [#50](https://github.com/DolganoffVLD/ai-for-developers-project-386/issues/50)
* **api:** описать контракт типов встреч, слотов и бронирований ([b9a1974](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/b9a197464058eaf72730e3049e146ab96224f970))
* **booking:** добавить гостю форму записи, экран успеха и сообщение о конфликте ([6b5faa9](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/6b5faa91d809d2fdb127d09484b31b4eea9aed4b))
* **booking:** отдавать владельцу предстоящие встречи всех типов ([5119bfb](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/5119bfbf180597da0934ce699f0bbe9acedb1267))
* **booking:** показать владельцу страницу «Предстоящие встречи» ([95e41db](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/95e41db13480c1a20b2cfa6a90347c09f405ad42))
* **booking:** показать гостю имя владельца на странице записи ([bacc2fe](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/bacc2fe44968c4adc5fc0afe3f1ffd8f1731dc3f))
* **booking:** показать гостю календарь и свободное время типа встречи ([46e71f0](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/46e71f0c3130f6c9bd964d543444b111fde88a89))
* **booking:** принимать запись гостя на слот и отвечать 409 на занятое время ([ac48219](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/ac48219410cf40fe97ae72506f6e522cf46078b8))
* **commitlint:** требовать ссылку на тикет в футере Refs ([81835b7](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/81835b7c38564c3db196387731b3f0bae3d0da15)), closes [#47](https://github.com/DolganoffVLD/ai-for-developers-project-386/issues/47)
* **event-types:** показать типы встреч гостю и добавить админку с формой создания ([d31007b](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/d31007b8ae78766dc6a1c12b9d078679bb202c27))
* **event-types:** хранить типы встреч в SQLite и отдавать список и создание ([5fd55ca](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/5fd55ca20e5f3c51c2433e7453e2a8e5a475da2c))
* **slots:** отдавать профиль владельца, тип встречи и свободные слоты ([cf92d92](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/cf92d92aaa47fc60c0c953d5d3bc4e485171f2c9))


### Исправления

* **api:** отвечать 422 по контракту на тело, которое не разбирается ([0d026bd](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/0d026bd0aaab32b76231b50c01ad5c2f5af8dcd2)), closes [#49](https://github.com/DolganoffVLD/ai-for-developers-project-386/issues/49)
* **booking:** брать текущий момент один раз на запрос записи ([4bc3687](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/4bc36870866a45cdbdbc726b1247b2b75e6ce02c))
* **ci:** не разбирать pr release-please выражением fromJSON в env ([50a41da](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/50a41da201b2774e68572f681802eb41a1e7d95b)), closes [#51](https://github.com/DolganoffVLD/ai-for-developers-project-386/issues/51)
* **commitlint:** проверять именно футер Refs, а не любое упоминание тикета ([0f012b6](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/0f012b642fbfb5a8a5d83f620c502ec0825d6dbd)), closes [#47](https://github.com/DolganoffVLD/ai-for-developers-project-386/issues/47)
