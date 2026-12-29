# Day 2: Exercise day

Create a `day02` folder and run `go mod init day02`, as you did yesterday.

## Warm-up: from memory (10 minutes)

Without looking at Day 1, write a program that declares an item, a quantity and a price, then prints the total with 2 decimals. Compare it with yesterday's code afterwards.

## Exercise A: Time converter (20 minutes)

Convert **10,000 seconds** into hours, minutes and seconds.

1. Store the total seconds in a variable.
2. Get the hours with `/`. Dividing two `int`s drops the remainder.
3. Use `%` to get what's left over, then split that into minutes and seconds.

Expected output: `2h 46m 40s`

## Exercise B: BMI calculator (15 minutes)

BMI is weight in kg divided by height in metres squared. Use a weight of **70** and a height of **1.75**.

1. Declare both as `float64`.
2. Calculate the BMI.
3. Print it with `%.1f`.

Expected output: `BMI: 22.9`

## Exercise C: Swap (15 minutes)

1. Create `a := "tea"` and `b := 42`, then print their types with `%T`.
2. Try swapping them with `a, b = b, a` and read the error.
3. Change `b` to `"coffee"` and swap again.

Expected output after the swap: `coffee tea`

## Check yourself

- Why does `7 / 2` give `3`?
- What is the difference between `:=` and `=`?
- Why did the first swap fail?
