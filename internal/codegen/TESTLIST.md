# Список тестов кодогенератора

## Программы

- [x] `main` без тела
- [x] `main` с одной инструкцией
- [x] Порядок: `OpCall main`, `OpHalt`, затем тело `main`
- [x] Адреса и метаданные функций: `Addr`, `Arity`, `NumLocals`

## Выражения

- [x] Целочисленный литерал -> `OpPushInt`
- [x] Литерал `float` -> `OpPushFloat`
- [x] Литерал `bool` (`true`) -> `OpPushBool`
- [x] Литерал `string` -> `OpPushString` (с пулом `Program.Strings`)
- [x] Унарный минус -> `OpNeg`
- [x] Бинарные `+`, `-`, `*`, `/`, `%`
- [x] Сравнения `==`, `!=`, `<`, `<=`, `>`, `>=` -> соответствующие опкоды
- [x] Приоритеты и ассоциативность через порядок опкодов
- [x] `OpPop` после выражения-инструкции с не-`void` типом
- [x] Без `OpPop` после вызова `void`-функции (в том числе в скобках)

## Логические операции (short-circuit)

- [x] `a && b` -> `OpDup`, `OpJumpIfFalse`, `OpPop`, правый операнд
- [x] `a || b` -> `OpDup`, `OpJumpIfTrue`, `OpPop`, правый операнд

## Глобальные переменные

- [x] С инициализатором -> `OpPushInt`, `OpStoreGlobal`
- [x] Без инициализатора -> `OpPushInt`, `OpStoreGlobal`
- [x] Чтение -> `OpLoadGlobal`
- [x] Присваивание -> `OpStoreGlobal`

## Локальные переменные

- [x] Объявление с инициализатором -> `OpPushInt`, `OpStoreLocal`
- [x] Объявление без инициализатора -> `OpPushInt`, `OpStoreLocal`
- [x] Чтение -> `OpLoadLocal`
- [x] Присваивание -> `OpStoreLocal`
- [x] Теневой идентификатор (shadowing) -> разные слоты

## Инструкции управления

- [x] `if` без `else` -> `OpJumpIfFalse`
- [x] `for` с предусловием -> `OpJump` (back-edge), `OpJumpIfFalse` (exit)
- [x] `for` без условия с `break` и `continue` -> `OpJump`

## Функции

- [x] Пользовательский вызов -> `OpCall`
- [x] Возврат значения -> `OpReturnVal`
- [x] Возврат без значения -> `OpReturn`
- [x] `void`-функция без явного `return` получает один `OpReturn` в конце
- [x] `void`-функция с `return;` получает два `OpReturn` (явный + финальный)
- [x] Параметры распределяются по слотам
- [x] `NumLocals` учитывает параметры

## Строки и массивы

- [x] Строковая конкатенация, `len`, `substr`, `toString` -> `OpPushString`, `OpAdd`, `OpCallLen`, `OpCallSubstr`, `OpCallToString`
- [x] Литерал массива -> `OpNewArray`
- [x] `make` -> `OpMakeArray`
- [x] Чтение и запись элемента массива -> `OpIndexGet`, `OpIndexSet`
- [x] `append` -> `OpCallAppend`

## Встроенные функции

- [x] `fmt.Println` -> `OpCallPrintln`
- [x] `fmt.ReadInt` -> `OpCallReadInt`
- [x] `abs` -> `OpCallAbs`
- [x] `min` -> `OpCallMin`, передаёт `argc`
- [x] `max` -> `OpCallMax`
- [x] `toFloat` -> `OpCallToFloat`
- [x] `toInt` -> `OpCallToInt`
- [x] `toString` -> `OpCallToString`
- [x] `len` -> `OpCallLen`
- [x] `substr` -> `OpCallSubstr`
- [x] `append` -> `OpCallAppend`
