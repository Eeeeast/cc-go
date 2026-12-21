# Список тестов кодогенератора

## Программы

- [x] `main` без тела
- [x] `main` с одной инструкцией
- [x] Порядок: `OpCall main`, `OpHalt`, затем тело `main`
- [x] Адреса и метаданные функций: `Addr`, `Arity`, `NumLocals`

## Выражения

- [x] Целочисленный литерал → `OpPushInt`
- [x] Литерал `float` → `OpPushFloat` (с `math.Float64bits`)
- [x] Литерал `bool` → `OpPushBool` (`arg=1` для `true`, `arg=0` для `false`)
- [x] Литерал `string` → `OpPushString` (с пулом `Program.Strings`)
- [x] Унарный минус → `OpNeg`
- [x] Логическое отрицание `!` → `OpNot`
- [x] Бинарные `+`, `-`, `*`, `/`, `%`
- [x] Сравнения `==`, `!=`, `<`, `<=`, `>`, `>=` → соответствующие опкоды
- [x] Приоритеты и ассоциативность через порядок опкодов
- [x] `OpPop` после выражения-инструкции с не-`void` типом
- [x] Без `OpPop` после вызова `void`-функции (в том числе в скобках)

## Логические операции (short-circuit)

- [x] `a && b` → `OpDup`, `OpJumpIfFalse`, `OpPop`, правый операнд
- [x] `a || b` → `OpDup`, `OpJumpIfTrue`, `OpPop`, правый операнд

## Глобальные переменные

- [x] С инициализатором → `OpPushInt`, `OpStoreGlobal`
- [x] Без инициализатора → `OpPushInt 0`, `OpStoreGlobal`
- [x] Чтение → `OpLoadGlobal`
- [x] Присваивание → `OpStoreGlobal`

## Локальные переменные

- [x] Объявление → `OpPushInt`, `OpStoreLocal`
- [x] Без инициализатора → `OpPushInt 0`, `OpStoreLocal`
- [x] Чтение → `OpLoadLocal`
- [x] Присваивание → `OpStoreLocal`
- [x] Теневой идентификатор (shadowing) → разные слоты

## Инструкции управления

- [x] `if` без `else` → `OpJumpIfFalse` на конец блока
- [x] `if` с `else` → `OpJumpIfFalse` + `OpJump`
- [x] `for` с предусловием → `OpJump` (back-edge), `OpJumpIfFalse` (exit)
- [x] `for` без условия → только `OpJump` (back-edge)
- [x] `break` → `OpJump` на конец цикла
- [x] `continue` → `OpJump` на пост-выражение (или на cond-адрес)

## Функции

- [x] Пользовательский вызов → `OpCall` с индексом
- [x] Возврат значения → `OpReturnVal`
- [x] Возврат без значения → `OpReturn`
- [x] `void`-функция без явного `return` получает один `OpReturn` в конце
- [x] `void`-функция с `return;` получает два `OpReturn` (явный + финальный)
- [x] Параметры распределяются по слотам
- [x] `NumLocals` учитывает параметры

## Строки и массивы

- [x] Строковая конкатенация, `len`, `substr`, `toString` → `OpPushString`, `OpCallLen`, `OpCallSubstr`, `OpCallToString`
- [x] Литерал массива → `OpNewArray`
- [x] `make` → `OpMakeArray`
- [x] Чтение и запись элемента массива → `OpIndexGet`, `OpIndexSet`
- [x] `append` → `OpCallAppend`

## Встроенные функции

- [x] `fmt.Println` → `OpCallPrintln`, `Arity=1`
- [x] `fmt.ReadInt` → `OpCallReadInt`, `Arity=0`
- [x] `fmt.ReadFloat` → `OpCallReadFloat`, `Arity=0`
- [x] `abs` → `OpCallAbs`, `Arity=1`
- [x] `min` → `OpCallMin`, `Arity=1..N`, передаёт argc
- [x] `max` → `OpCallMax`, `Arity=1..N`, передаёт argc
- [x] `toFloat` → `OpCallToFloat`
- [x] `toInt` → `OpCallToInt`
- [x] `toString` → `OpCallToString`
- [x] `len` → `OpCallLen`
- [x] `substr` → `OpCallSubstr`
- [x] `append` → `OpCallAppend`
