# Список приёмочных тестов

## Успешные программы (`tests/data/features/`)

Базовые конструкции:

- [x] `arith` — арифметика, приоритеты, скобки, унарный минус
- [x] `variables` — объявление, инициализация, доступ, присваивание
- [x] `globals` — глобальная переменная, изменение из функции
- [x] `shadowing` — затенение во вложенном блоке
- [x] `functions` — функции без параметров, с параметрами, с возвратом
- [x] `paren_void_call` — вызов `void`-функции в скобках как инструкция-выражение
- [x] `builtins` — встроенные `abs`, `min`, `max`

Управляющие конструкции:

- [x] `is_leap_year` — ветвление `if`/`else`
- [x] `factorial` — цикл `for` с предусловием
- [x] `fibonacci` — рекурсивный вызов
- [x] `mutual_recursion` — взаимная рекурсия
- [x] `break_continue` — `break` и `continue`
- [x] `for_clause` — трёхчастный `for`

Типы и данные:

- [x] `bool_logic` — `bool`, `&&`, `||`, `!`, short-circuit
- [x] `short_circuit` — побочный эффект правого операнда при short-circuit
- [x] `two_numeric_types` — `int`, `float`, `toFloat`, `toInt`
- [x] `sqrt_newton` — float-арифметика в цикле
- [x] `strings` — строки, UTF-8 `len`/`substr`, конкатенация, сравнения, `toString` (int/bool/float), `toInt`/`toFloat`, `fmt.ReadLine`
- [x] `arrays` — `type`, литералы массивов, `make`, `append`, передача по ссылке, многомерные массивы

Алгоритмы:

- [x] `sieve_30` — решето Эратосфена, N=30
- [x] `sieve_50` — решето Эратосфена, N=50
- [x] `sieve_100` — решето Эратосфена, N=100

Прочее:

- [x] `comments` — строчные и блочные комментарии

## Программы с ошибками (`tests/data/errors/`)

Лексика/парсинг:

- [x] `missing_semicolon` — отсутствие `;`
- [x] `invalid_assign_paren` — цель присваивания в скобках `(a)[0] = 1;` (нарушение правила `assignable`)

Семантика — выражения (правила 1, 2, 3):

- [x] `arith_int_float` — смешение `int` и `float` в арифметике
- [x] `mod_float` — `%` на `float`
- [x] `logical_int` — `&&` на `int`
- [x] `not_int` — `!` на `int`
- [x] `neg_bool` — `-` на `bool`
- [x] `compare_lt_mismatch` — `<` на операндах разных типов
- [x] `compare_le_mismatch` — `<=` на операндах разных типов
- [x] `compare_gt_mismatch` — `>` на операндах разных типов
- [x] `compare_ge_mismatch` — `>=` на операндах разных типов
- [x] `eq_mismatch` — `==` на операндах разных типов
- [x] `neq_mismatch` — `!=` на операндах разных типов

Семантика — инструкции (правила 6, 7):

- [x] `if_int` — условие `if` не `bool`
- [x] `for_int` — условие `for` не `bool`
- [x] `break_outside` — `break` вне цикла
- [x] `continue_outside` — `continue` вне цикла

Семантика — переменные, типы и имена (правила 8, 9, 10):

- [x] `undeclared_read` — чтение неизвестной переменной
- [x] `duplicate_var` — дубликат в одной области видимости
- [x] `duplicate_global` — повторное объявление глобальной переменной
- [x] `reserved_var` — зарезервированное имя переменной
- [x] `reserved_func` — объявление функции с зарезервированным именем
- [x] `reserved_param` — объявление параметра с зарезервированным именем
- [x] `cyclic_type` — циклическое определение типа

Семантика — функции (правила 11–15):

- [x] `missing_main` — нет точки входа
- [x] `main_params` — `main` с параметрами или возвратом
- [x] `call_main` — явный вызов `main`
- [x] `duplicate_func` — повторное объявление функции на верхнем уровне
- [x] `unknown_func` — неизвестная функция
- [x] `shadowed_func` — вызов переменной как функции
- [x] `wrong_arity_user` — неверная арность пользовательской функции
- [x] `wrong_arity_builtin` — неверная арность встроенной
- [x] `min_no_args` — вызов `min` без аргументов
- [x] `max_no_args` — вызов `max` без аргументов
- [x] `missing_return` — нет `return` на всех путях
- [x] `void_returns_value` — `return expr` в `void`-функции
- [x] `nonvoid_bare_return` — `return;` в не-`void`-функции

Семантика — контекст типов (правило 4):

- [x] `init_type_mismatch` — несовпадение в инициализаторе
- [x] `assign_type_mismatch` — несовпадение в присваивании
- [x] `arg_type_mismatch` — несовпадение аргумента
- [x] `return_type_mismatch` — возврат значения несовместимого типа

Семантика — правило 5 (массивы и `make`/`a[i]`):

- [x] `array_lit_non_array` — литерал `T{...}` с не-массивным `T`
- [x] `make_non_array` — `make(T, n)` с не-массивным `T`
- [x] `make_len_not_int` — длина `make` не `int`
- [x] `index_not_int` — индекс `a[i]` не `int`
- [x] `index_string` — индексация строки
- [x] `index_int` — индексация числа
- [x] `index_call_non_array` — индексация вызова, не возвращающего массив

Рантайм — арифметика и ввод (правила 1, 2, 4):

- [x] `div0` — деление на ноль
- [x] `int_add_overflow` — переполнение `int`
- [x] `bad_int_input` — некорректный ввод `int`

Рантайм — строки и массивы (правила 5, 6, 7, 8):

- [x] `substr_bounds` — выход за границы строки в `substr`
- [x] `array_bounds` — выход за границы массива при индексации
- [x] `toint_empty` — `toInt("")`
- [x] `toint_bad` — `toInt("abc")`
- [x] `toint_overflow` — `toInt` с переполнением `int64`
- [x] `tofloat_empty` — `toFloat("")`
- [x] `tofloat_bad` — `toFloat("abc")`
- [x] `tofloat_inf` — `toFloat("Inf")`
- [x] `tofloat_nan` — `toFloat("NaN")`
- [x] `make_len_negative` — `make(T, -1)`
- [x] `make_len_too_large` — `make(T, 9223372036854775807)` (невозможно выделить массив)
