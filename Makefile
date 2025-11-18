.PHONY: build run clean test visualize

# Build the simulator
build:
	@echo "Building MMO Economy Simulator..."
	go build -o simulator cmd/simulator/main.go
	@echo "Build complete! Binary: ./simulator"

# Run the simulation
run:
	@echo "Running simulation..."
	@mkdir -p output
	go run cmd/simulator/main.go

# Build and run
all: build
	@echo "Running simulator..."
	./simulator

# Clean output and binaries
clean:
	@echo "Cleaning up..."
	rm -f simulator
	rm -rf output/*.csv output/*.png
	@echo "Clean complete!"

# Run Go tests
test:
	@echo "Running tests..."
	go test ./...

# Visualize results (requires Python with pandas and matplotlib)
visualize:
	@echo "Generating visualizations..."
	python3 scripts/visualize.py

# Install Python dependencies
install-viz-deps:
	@echo "Installing Python dependencies..."
	pip3 install pandas matplotlib

# Full workflow: build, run, and visualize
workflow: clean run visualize
	@echo "Complete workflow finished!"
