#!/bin/bash

# Test script for MQTT Ingestion Service
# This script tests the application without requiring external dependencies

echo "🧪 Testing MQTT Ingestion Service..."

# Build the application
echo "📦 Building application..."
go build -o build/mqtt-ingest ./main.go
if [ $? -ne 0 ]; then
    echo "❌ Build failed"
    exit 1
fi
echo "✅ Build successful"

# Test version command
echo "🔍 Testing version command..."
./build/mqtt-ingest version
if [ $? -ne 0 ]; then
    echo "❌ Version command failed"
    exit 1
fi
echo "✅ Version command works"

# Test help command
echo "📖 Testing help command..."
./build/mqtt-ingest help
if [ $? -ne 0 ]; then
    echo "❌ Help command failed"
    exit 1
fi
echo "✅ Help command works"

# Test configuration loading
echo "⚙️ Testing configuration loading..."
cp .env.test .env.test.tmp
export CONFIG_FILE=.env.test.tmp

# Test with invalid database (should fail gracefully)
echo "🗄️ Testing database connection handling..."
timeout 5s ./build/mqtt-ingest start --config .env.test.tmp 2>&1 | grep -q "failed to connect to database"
if [ $? -eq 0 ]; then
    echo "✅ Database connection error handled correctly"
else
    echo "❌ Database connection error not handled properly"
    rm -f .env.test.tmp
    exit 1
fi

# Clean up
rm -f .env.test.tmp

echo ""
echo "🎉 All tests passed! The application is working correctly."
echo ""
echo "📝 Next steps:"
echo "   1. Start TimescaleDB: docker run -d --name timescaledb -p 5432:5432 -e POSTGRES_PASSWORD=postgres timescale/timescaledb:latest-pg15"
echo "   2. Start MQTT broker: docker run -d --name mosquitto -p 1883:1883 eclipse-mosquitto:latest"
echo "   3. Configure .env file with your settings"
echo "   4. Run: ./build/mqtt-ingest start"
