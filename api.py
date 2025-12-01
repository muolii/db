from flask import Flask, request, jsonify
import json
import os
import jellyfish

KNOWN_INSTITUTIONS_FILE = 'known_institutions.txt'
ACRONYM_FILE = 'acronym_map.json'
SIMILARITY_THRESHOLD = 0.85
MIN_NAME_LENGTH = 4 

print("--- Loading Data Cleaning API (Jaro-Winkler + Length Check) ---")

# Load Acronyms
acronym_map = {}
if os.path.exists(ACRONYM_FILE):
    try:
        with open(ACRONYM_FILE, 'r') as f:
            acronym_map = json.load(f)
        print(f"Loaded {len(acronym_map)} acronyms.")
    except Exception as e:
        print(f"Error loading acronyms: {e}")

# Load Known Institutions List
known_names = []
if os.path.exists(KNOWN_INSTITUTIONS_FILE):
    try:
        with open(KNOWN_INSTITUTIONS_FILE, 'r', encoding='utf-8') as f:
            known_names = [line.strip() for line in f if line.strip()]
        known_names = list(set(known_names))
        print(f"Loaded {len(known_names)} institution names.")
    except Exception as e:
        print(f"Error loading known institutions: {e}")
        exit(1)
else:
    print(f"Error: '{KNOWN_INSTITUTIONS_FILE}' not found.")
    exit(1)

app = Flask(__name__)

@app.route("/predict", methods=["POST"])
def predict():
    try:
        data = request.json
        bad_name = data.get('name', '').strip()
        
        if not bad_name:
            return jsonify({"error": "No name provided"}), 400

        # Acronym Check 
        if bad_name in acronym_map:
            return jsonify({
                "suggestion": acronym_map[bad_name], 
                "score": 2.00 # Score of 2 for acronym mapping to distinguish from other checks
            })

        # Length Check 
        # If it's not an acronym and it's too short - check 
        if len(bad_name) < MIN_NAME_LENGTH:
            return jsonify({
                "suggestion": "N/A",
                "score": 0.0,
                "best_match": "Ignored (Too Short)"
            })

        # Jaro-Winkler  
        best_score = 0.0
        best_match = "N/A"

        for name in known_names:
            score = jellyfish.jaro_winkler_similarity(bad_name, name)
            if score > best_score:
                best_score = score
                best_match = name
                if score == 1.0: break
        
        # Threshold Check 
        if best_score >= SIMILARITY_THRESHOLD:
            return jsonify({
                "suggestion": best_match, 
                "score": best_score
            })
        else:
            return jsonify({
                "suggestion": "N/A", 
                "score": best_score,
                "best_match": best_match
            })

    except Exception as e:
        return jsonify({"error": str(e)}), 500

if __name__ == "__main__":
    app.run(debug=True, port=5000)