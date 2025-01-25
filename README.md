# Event Logging

A distributed system implementation of simple logging system which send events from several nodes to a centralized log server that will collect them all in one place.

## Project Structure

- `node.go`: Main node implementation for TCP communication
- `logger.go`: Logging functionality
- `generator.py`: Message generation utility
- Jupyter notebooks for analysis:
  - `scenario_1_graph_analysis.ipynb`
  - `scenario_2_graph_analysis.ipynb`

## Getting Started

### Prerequisites

- Go 1.x
- Python 3.x
- Jupyter Notebook (for analysis)

### Running a Node

To start a node, use the following command:

```sh
go run node.go <name> <host> <port>
```
## Parameters

| Parameter | Description |
|-----------|-------------|
| `name`    | Unique identifier for the node |
| `host`    | Host address to connect to |
| `port`    | Port number for TCP connection |

## Input Format

Messages should follow the format:
> `<timestamp> <message>`

## Analysis

### Jupyter Notebooks
- Run `scenario_1_graph_analysis.ipynb` for first scenario analysis
- Run `scenario_2_graph_analysis.ipynb` for second scenario analysis

### Output Files
Output logs are stored in the `logs/` directory:
- `scenario1_output.txt`
- `scenario2_output.txt`