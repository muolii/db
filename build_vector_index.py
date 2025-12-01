import torch
from sentence_transformers import SentenceTransformer
import pandas as pd
from tqdm import tqdm

KNOWN_INSTITUTIONS_FILE = 'known_institutions.txt'
OUTPUT_VECTOR_INDEX = 'institution_vectors.pt'
EMBEDDING_MODEL_NAME = 'all-MiniLM-L6-v2'

def main():
    print(f"--- Building Similarity Vector Index ---")
    
    # Load the list of known names
    try:
        names_df = pd.read_csv(KNOWN_INSTITUTIONS_FILE, header=None, names=['name'])
        known_names = names_df['name'].dropna().unique().tolist()
        print(f"Loaded {len(known_names)} unique institution names.")
    except FileNotFoundError:
        print(f"Error: '{KNOWN_INSTITUTIONS_FILE}' not found.")
        print("Please run 'create_training_data.py' first to generate this file.")
        return

    # Load the Sentence Transformer model
    print(f"Loading sentence-transformer model '{EMBEDDING_MODEL_NAME}'...")
    device = 'cuda' if torch.cuda.is_available() else 'cpu'
    print(f"Using device: {device}")
    embed_model = SentenceTransformer(EMBEDDING_MODEL_NAME, device=device)

    # Encode all known names into vectors
    print("Encoding all known institution names into vectors...")
    with torch.no_grad():
        known_vectors = embed_model.encode(
            known_names, 
            show_progress_bar=True, 
            device=device, 
            convert_to_tensor=True
        )
    
    known_vectors = known_vectors.cpu()

    # Save the vector index
    data_to_save = {
        'names': known_names,
        'vectors': known_vectors
    }
    
    torch.save(data_to_save, OUTPUT_VECTOR_INDEX)
    print(f"\n--- Success! ---")
    print(f"Similarity vector index saved to '{OUTPUT_VECTOR_INDEX}'.")
    print(f"Index contains {known_vectors.shape[0]} vectors of dimension {known_vectors.shape[1]}.")

if __name__ == "__main__":
    main()