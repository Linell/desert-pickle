.PHONY: build run clean tidy fda fda-check

build: tidy
	go build -o desert-pickle-daemon .

run: build
	./desert-pickle-daemon

# Register with local Inngest dev server (run after 'make run' in another terminal)
# Note: Uses default port 8690. Adjust if using custom server.address in config.
register:
	curl -X PUT http://localhost:8690/api/inngest

tidy:
	go mod tidy

clean:
	rm -f desert-pickle-daemon

# Open Full Disk Access settings and show instructions
fda:
	@echo "Opening Full Disk Access settings..."
	@echo ""
	@echo "To grant access to desert-pickle-daemon:"
	@echo "  1. Click the '+' button"
	@echo "  2. Navigate to: $(CURDIR)"
	@echo "  3. Select 'desert-pickle-daemon' and click Open"
	@echo "  4. Restart the app after granting access"
	@echo ""
	@open "x-apple.systempreferences:com.apple.settings.PrivacySecurity.extension?Privacy_AllFiles"

# Check if Full Disk Access is working for Apple Notes attachments
fda-check:
	@ls ~/Library/Group\ Containers/group.com.apple.notes/ >/dev/null 2>&1 \
		&& echo "Full Disk Access: OK" \
		|| (echo "Full Disk Access: DENIED - run 'make fda' to fix" && exit 1)
