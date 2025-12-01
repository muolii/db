with open('known_institutions.txt', 'r', encoding='utf-8') as f:
    lines = f.readlines()

cleaned = []

for line in lines:
    line = line.rstrip()
    
    if line.strip() == 'count' or not line.strip():
        continue
    
    parts = line.split('\t')
    name = parts[0].strip()
    
    if not name:
        continue
    
    cleaned.append(name)

with open('known_institutions.txt', 'w', encoding='utf-8') as f:
    f.write('\n'.join(cleaned) + '\n')

print(f"Cleaned {len(cleaned)} institutions (removed all counts)")

