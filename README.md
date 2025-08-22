# Go Full Text Search

This project implements a simple full-text search engine in Go. It is designed to index and search large text datasets efficiently, such as Wikipedia abstracts. The codebase is modular, with separate components for document parsing, tokenization, indexing, and filtering.

## General Description

- **main.go**: Entry point of the application. Handles loading data, building the index, and processing search queries.
- **utils/**: Contains utility packages for the core search engine logic:
  - `document.go`: Handles document parsing and representation.
  - `tokenizer.go`: Responsible for breaking text into searchable tokens.
  - `index.go`: Builds and manages the inverted index for fast search.
  - `filter.go`: Implements filtering logic to refine search results based on various criteria.

## Filters

The filtering system allows you to narrow down search results based on specific conditions. Filters can be applied to:
- **Document fields**: Such as title, abstract, or other metadata.
- **Token properties**: For example, filtering out stop words or applying stemming.
- **Custom rules**: You can extend the filter logic to support additional criteria, such as date ranges, document length, or specific keywords.

Filters are implemented in `utils/filter.go` and are designed to be composable, so you can combine multiple filters to create complex search queries.


## Download Wikipedia Abstract File

You can download the Wikipedia abstract XML file used for indexing from the official Wikimedia dumps:

- [enwiki-20210820-abstract1.xml.gz (Wikimedia)](https://dumps.wikimedia.org/enwiki/20210820/enwiki-20210820-abstract1.xml.gz)

Place the downloaded file in the project directory before running the application.

## Getting Started

1. **Install dependencies**:
   ```sh
   go mod tidy
   ```
2. **Build and run**:
   ```sh
   go run main.go
   ```
3. **Index your data**: Place your XML or text files (e.g., Wikipedia abstracts) in the project directory and update the code to point to your data source.

## Example Usage

- Search for documents containing specific keywords.
- Apply filters to restrict results to certain document types or properties.

## License

MIT License
