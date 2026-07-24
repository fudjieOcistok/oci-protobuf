
proto:
	@echo "Formatting code with buf..."
	@buf format -w .
	@echo "Generating Protobuf files..."
	@buf generate
	@echo "Removing ,omitempty from generated files..."
	@find . -name "*.pb.go" -exec sed -i 's/,omitempty//g' {} +

	