from pathlib import Path

data = (Path(__file__).parent.parent / "input.txt").read_text()

current_number = ""
numbers = []
numbers_set = {}
max_number = {}
result = 1

for char in data:
    if char == "\n":
        numbers.append(int(current_number))
        current_number = ""
    else:
        current_number += char

if current_number != "":
    numbers.append(int(current_number))

for i in range(len(numbers)):
    if numbers[i] in numbers_set:
        numbers_set[numbers[i]] += 1
    else:
        numbers_set[numbers[i]] = 1

                
for i in numbers_set:
    if len(max_number) < 3:
        max_number[i] = numbers_set[i]
    else:
        min_key = None

        for key in max_number:
            if min_key is None or max_number[key] < max_number[min_key]:
                min_key = key

        if numbers_set[i] > max_number[min_key]:
            del max_number[min_key]
            max_number[i] = numbers_set[i]

for i in max_number:
    result *= i
    
print(numbers)
print(numbers_set)
print(max_number)
print(result)
