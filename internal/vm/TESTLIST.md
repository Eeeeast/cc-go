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
- [x] `OpAdd` для `float`
- [x] `OpNeg` для `int`
- [x] Переполнение при `OpNeg` (`-MinInt64`)

## Ошибки арифметики

- [x] Деление на ноль (`int` и `float`)
- [x] Остаток от деления на ноль
- [x] Переполнение при `OpAdd`, `OpSub`, `OpMul`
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

- [x] `OpCallToFloat` — `int` → `float` и `string` → `float`
- [x] `OpCallToInt` — `float` → `int` (округление к нулю) и `string` → `int`
- [x] `OpCallToInt` при переполнении — `integer overflow in toInt`
- [x] `OpCallToString` — форматирование значения в `string`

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
- [x] `OpCallReadFloat` — корректный ввод, в том числе экспонента
- [x] `OpCallReadFloat` на `Inf`, `NaN`, пустой строке — ошибка

## Встроенные функции

- [x] `OpCallAbs` для положительных и отрицательных
- [x] `OpCallAbs` при `MinInt64` — переполнение
- [x] `OpCallMin` для двух аргументов
- [x] `OpCallMax` для двух аргументов
- [x] `OpCallMin` вариативный (5 аргументов)
- [x] `OpCallMin` с нулём аргументов — ошибка

## Прочее

- [x] Неизвестный опкод
