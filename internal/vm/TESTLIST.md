# Список тестов виртуальной машины

## Стек

- [x] `OpPushInt` кладёт `int`
- [x] `OpPushFloat` кладёт `float`
- [x] `OpPushBool` кладёт `bool`
- [x] `OpPushString` кладёт `string` из пула констант
- [x] `OpDup` дублирует вершину стека
- [x] `OpPop` снимает значение
- [x] `OpPop` на пустом стеке даёт `stack underflow`

## Арифметика

- [x] `OpAdd`, `OpSub`, `OpMul`, `OpDiv`, `OpMod` для `int`
- [x] `OpDiv` с округлением к нулю (`-7 / 2 == -3`)
- [x] `OpMod` со знаком делимого (`-7 % 2 == -1`)
- [x] `OpMod` для `MinInt64 % -1` возвращает `0`
- [x] `OpAdd` для `float`
- [x] `OpNeg` для `int`
- [x] Переполнение при `OpNeg` (`-MinInt64`)

## Ошибки арифметики

- [x] Деление на ноль (`int` и `float`)
- [x] Остаток от деления на ноль
- [x] Переполнение при `OpAdd`, `OpSub`, `OpMul`
- [x] Переполнение при `OpDiv` (`MinInt64 / -1`)
- [x] `OpMod` для `float` — `unsupported operator`

## Логические операции

- [x] `OpNot` для `bool`
- [x] `OpNot` для `int` — `unsupported operator`

## Сравнения

- [x] `OpEq`, `OpNeq` для `int`
- [x] `OpLt`, `OpLte`, `OpGt`, `OpGte` для `int`
- [x] `OpLt` для `float`

## Переходы

- [x] `OpJump` — безусловный переход
- [x] `OpJumpIfFalse` — переход при `false`
- [x] `OpJumpIfFalse` не срабатывает при `true`
- [x] `OpJumpIfTrue` — переход при `true`

## Преобразования

- [x] `OpCallToFloat` — `int` -> `float` и `string` -> `float`
- [x] `OpCallToInt` — `float` -> `int` (округление к нулю) и `string` -> `int`
- [x] `OpCallToInt` при переполнении — `integer overflow in toInt`
- [x] `OpCallToString` — форматирование `int`, `float` и `bool` в `string`
- [x] `OpCallToInt` и `OpCallToFloat` при невалидной строке — ошибка
- [x] `OpCallToFloat` — `int` -> `float` и `string` -> `float` (включая экспоненту, `_` и шестнадцатеричный формат)
- [x] `OpCallToInt` и `OpCallToFloat` при невалидной строке или переполнении `float` — ошибка

## Строки

- [x] Конкатенация UTF-8 строк через `OpAdd`
- [x] `OpCallLen` для UTF-8 строки (подсчёт рун)
- [x] `OpCallSubstr` для UTF-8 строки
- [x] `OpCallSubstr` при выходе за границы — ошибка

## Массивы

- [x] `OpMakeArray` создаёт массив значений по умолчанию
- [x] `OpMakeArray` при отрицательной длине — ошибка
- [x] `OpIndexSet` и `OpIndexGet` — запись и чтение элементов
- [x] `OpIndexGet` при выходе за границы — ошибка
- [x] `OpIndexSet` при выходе за границы — ошибка
- [x] `OpCallAppend` создаёт новый массив с добавленным элементом
- [x] `OpCallLen` для массива и вывод через `OpCallPrintln`

## Глобальные переменные

- [x] `OpStoreGlobal` и `OpLoadGlobal` работают вместе
- [x] `OpLoadGlobal` с невалидным слотом
- [x] `OpStoreGlobal` с невалидным слотом

## Локальные переменные

- [x] `OpLoadLocal` и `OpStoreLocal` внутри функции
- [x] `OpLoadLocal` вне функции — ошибка
- [x] `OpStoreLocal` вне функции — ошибка

## Функции

- [x] `OpCall` с `OpReturnVal` возвращает значение
- [x] `OpCall` с `OpReturn` без значения
- [x] `OpCall` с параметрами
- [x] `OpCall` с невалидным индексом
- [x] `OpReturn` вне функции — ошибка
- [x] `OpReturnVal` вне функции — ошибка

## Остановка

- [x] `OpHalt` останавливает выполнение

## Ввод и вывод

- [x] `OpCallPrintln` печатает и не оставляет значения на стеке
- [x] `OpCallReadInt` — корректный ввод, пробелы вокруг
- [x] `OpCallReadInt` на пустой строке — ошибка
- [x] `OpCallReadInt` на нечисловой строке — ошибка
- [x] `OpCallReadInt` при EOF — ошибка
- [x] `OpCallReadFloat` — корректный ввод (экспонента, `_`, шестнадцатеричный формат)
- [x] `OpCallReadFloat` на `Inf`, `NaN`, переполнении, нечисловой и пустой строке — ошибка
- [x] `OpCallReadLine` — чтение до LF/CRLF/EOF, обрезка завершающего `\r`, сохранение пробелов и табуляций
- [x] `OpCallReadLine` на пустой строке и при EOF без данных — ошибка при EOF

## Встроенные функции

- [x] `OpCallAbs` для положительных и отрицательных
- [x] `OpCallAbs` при `MinInt64` — переполнение
- [x] `OpCallMin` для двух аргументов
- [x] `OpCallMax` для двух аргументов
- [x] `OpCallMin` вариативный (5 аргументов)
- [x] `OpCallMin` с нулём аргументов — ошибка

## Прочее

- [x] Неизвестный опкод
