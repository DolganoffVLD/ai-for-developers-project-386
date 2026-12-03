# Changelog

## 0.1.0 (2026-12-03)


### Новое

* **api:** контракт API бронирования ([15be5bb](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/15be5bb3eb0204f0284dd0192b9e40961b01d7ac))
* **api:** обращаться к API через SDK, сгенерированный hey-api ([487919a](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/487919a00f8398e7f109477b854fbcdd7a01042f))
* **api:** обращаться к API через SDK, сгенерированный hey-api ([1da9613](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/1da96136e4427efb870cd9d8dd989e1ca084a6b8)), closes [#50](https://github.com/DolganoffVLD/ai-for-developers-project-386/issues/50)
* **api:** описать контракт типов встреч, слотов и бронирований ([b9a1974](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/b9a197464058eaf72730e3049e146ab96224f970))
* **booking:** гость записывается на слот, конфликт понятен ([66bf0b9](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/66bf0b98ce5571e35d33d464050d71a3bf89d4e6))
* **booking:** добавить гостю форму записи, экран успеха и сообщение о конфликте ([6b5faa9](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/6b5faa91d809d2fdb127d09484b31b4eea9aed4b))
* **booking:** отдавать владельцу предстоящие встречи всех типов ([5119bfb](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/5119bfbf180597da0934ce699f0bbe9acedb1267))
* **booking:** показать владельцу страницу «Предстоящие встречи» ([95e41db](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/95e41db13480c1a20b2cfa6a90347c09f405ad42))
* **booking:** показать гостю имя владельца на странице записи ([bacc2fe](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/bacc2fe44968c4adc5fc0afe3f1ffd8f1731dc3f))
* **booking:** показать гостю календарь и свободное время типа встречи ([46e71f0](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/46e71f0c3130f6c9bd964d543444b111fde88a89))
* **booking:** предстоящие встречи владельца ([b1d3b3c](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/b1d3b3cfad4f83bba3af825c1a00611485adf3ee))
* **booking:** принимать запись гостя на слот и отвечать 409 на занятое время ([ac48219](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/ac48219410cf40fe97ae72506f6e522cf46078b8))
* **booking:** свободные слоты гостя в календаре ([1dbb401](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/1dbb401e06b88265be049d58c2d6c6975284eec8))
* **commitlint:** требовать ссылку на тикет в футере Refs ([e894feb](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/e894feb50a1fee794a6b8710151b04a2e7a65d17))
* **commitlint:** требовать ссылку на тикет в футере Refs ([81835b7](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/81835b7c38564c3db196387731b3f0bae3d0da15)), closes [#47](https://github.com/DolganoffVLD/ai-for-developers-project-386/issues/47)
* **event-types:** показать типы встреч гостю и добавить админку с формой создания ([d31007b](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/d31007b8ae78766dc6a1c12b9d078679bb202c27))
* **event-types:** типы встреч — владелец создаёт, гость видит список ([5b5beb6](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/5b5beb6060ce5502afdf7d02636200c69e4d1729))
* **event-types:** хранить типы встреч в SQLite и отдавать список и создание ([5fd55ca](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/5fd55ca20e5f3c51c2433e7453e2a8e5a475da2c))
* **slots:** отдавать профиль владельца, тип встречи и свободные слоты ([cf92d92](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/cf92d92aaa47fc60c0c953d5d3bc4e485171f2c9))


### Исправления

* **api:** отвечать 422 по контракту на тело, которое не разбирается ([0d026bd](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/0d026bd0aaab32b76231b50c01ad5c2f5af8dcd2)), closes [#49](https://github.com/DolganoffVLD/ai-for-developers-project-386/issues/49)
* **api:** отвечать строго по контракту на некорректные запросы ([27e4c36](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/27e4c36e0084532d9601f989af251b576cf4ea53))
* **booking:** брать текущий момент один раз на запрос записи ([4bc3687](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/4bc36870866a45cdbdbc726b1247b2b75e6ce02c))
* **booking:** исправления по ревью спецификации бронирования ([e1820e3](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/e1820e3dd0b73f263c7997843ddf309753a05a4a))
* **ci:** не разбирать pr release-please выражением fromJSON в env ([927e0d6](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/927e0d66e07022f2eeaae6cd08fe6d50876ee146))
* **ci:** не разбирать pr release-please выражением fromJSON в env ([50a41da](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/50a41da201b2774e68572f681802eb41a1e7d95b)), closes [#51](https://github.com/DolganoffVLD/ai-for-developers-project-386/issues/51)
* **commitlint:** проверять именно футер Refs, а не любое упоминание тикета ([0f012b6](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/0f012b642fbfb5a8a5d83f620c502ec0825d6dbd)), closes [#47](https://github.com/DolganoffVLD/ai-for-developers-project-386/issues/47)


### Откаты

* **auth:** вернуть main к заданию — один владелец без входа ([57ca7a2](https://github.com/DolganoffVLD/ai-for-developers-project-386/commit/57ca7a27f702cccf3e8aea93136fe27e3cfff0f6))
