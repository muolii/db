import pandas as pd
import os
from collections import Counter

csv_filename = 'snapshot.csv'
output_filename = 'institution_counts.txt'

columns_to_scan = ['university', 'bachelors', 'doctorate']

if not os.path.exists(csv_filename):
    print(f"Error: '{csv_filename}' not found.")
    print("Please make sure the script is in the same directory as your snapshot.csv file.")
else:
    try:
        df = pd.read_csv(csv_filename)

        institution_counter = Counter()

        found_columns = []

        for col in columns_to_scan:
            if col in df.columns:
                found_columns.append(col)
                counts = df[col].value_counts()
                institution_counter.update(counts.to_dict())
            else:
                print(f"Warning: Column '{col}' not found in {csv_filename}. Skipping it.")

        if not found_columns:
            print("Error: None of the specified columns were found.")
            print(f"Available columns: {df.columns.tolist()}")
        else:
            final_counts_series = pd.Series(institution_counter).sort_values(ascending=False)

            final_counts_series.to_csv(output_filename, header=['count'], sep='\t')

            print(f"Successfully created '{output_filename}'.")
            print(f"File now contains combined counts from: {', '.join(found_columns)}")
            print("\nTop 20 most common institutions (across all columns):")
            print(final_counts_series.head(20))

    except Exception as e:
        print(f"An error occurred: {e}")