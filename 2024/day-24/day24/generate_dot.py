#!/usr/bin/env python3

from pathlib import Path

input_text = Path(__file__).with_name("input.txt").read_text()

lines = input_text.strip().split('\n')

# Parse initial values
initial_values = {}
gates = []

for line in lines:
    line = line.strip()
    if not line:
        continue

    if ':' in line and '->' not in line:
        # Initial value
        name, value = line.split(':')
        initial_values[name.strip()] = value.strip()
    elif '->' in line:
        # Gate definition
        gates.append(line)

# Generate dot file
print("digraph {")
print("  rankdir=TB;")
print()

# Add initial value nodes
print("  // Initial values")
for name, value in sorted(initial_values.items()):
    print(f'  {name} [label="{name}: {value}", shape=box];')
print()

# Add gates and connections
print("  // Logic gates")
for gate_line in gates:
    parts = gate_line.split('->')
    output = parts[1].strip()

    # Parse the left side
    left = parts[0].strip()

    # Find the operation (check XOR before OR since OR is substring of XOR)
    op = None
    for possible_op in ['XOR', 'AND', 'OR']:
        if possible_op in left:
            op = possible_op
            break

    if op:
        inputs = left.split(op)
        input1 = inputs[0].strip()
        input2 = inputs[1].strip()

        # Create gate node
        gate_id = gate_line
        print(f'  "{gate_id}" [label="{op}", shape=ellipse];')

        # Create edges
        print(f'  {input1} -> "{gate_id}";')
        print(f'  {input2} -> "{gate_id}";')
        print(f'  "{gate_id}" -> {output};')
        print()

print("}")
