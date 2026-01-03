#!/bin/bash

# Project Setup Verification Script
# This script verifies that all files are in place

echo "🔍 WhatsApp Mini - Project Setup Verification"
echo "=============================================="
echo ""

# Color codes
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Counters
PASSED=0
FAILED=0

# Function to check if file exists
check_file() {
    if [ -f "$1" ]; then
        echo -e "${GREEN}✓${NC} $1"
        ((PASSED++))
    else
        echo -e "${RED}✗${NC} $1 (missing)"
        ((FAILED++))
    fi
}

# Function to check if directory exists
check_dir() {
    if [ -d "$1" ]; then
        echo -e "${GREEN}✓${NC} $1/"
        ((PASSED++))
    else
        echo -e "${RED}✗${NC} $1/ (missing)"
        ((FAILED++))
    fi
}

echo "📁 Checking Frontend Structure..."
check_dir "frontend"
check_dir "frontend/app"
check_dir "frontend/public"
check_file "frontend/package.json"
check_file "frontend/next.config.js"
check_file "frontend/jsconfig.json"
check_file "frontend/app/layout.js"
check_file "frontend/app/page.js"
check_file "frontend/app/globals.css"
check_file "frontend/Dockerfile"
echo ""

echo "📁 Checking Backend Structure..."
check_dir "backend"
check_dir "backend/cmd"
check_dir "backend/internal"
check_dir "backend/internal/config"
check_dir "backend/internal/database"
check_dir "backend/internal/handlers"
check_dir "backend/internal/middleware"
check_dir "backend/internal/models"
check_dir "backend/internal/repository"
check_dir "backend/internal/services"
check_dir "backend/pkg"
check_file "backend/main.go"
check_file "backend/go.mod"
check_file "backend/go.sum"
check_file "backend/internal/config/config.go"
check_file "backend/internal/database/database.go"
check_file "backend/Dockerfile"
echo ""

echo "📁 Checking Database & Docker..."
check_dir "database"
check_file "database/init.sql"
check_file "docker-compose.yml"
echo ""

echo "📁 Checking Documentation..."
check_file "README.md"
check_file "QUICKSTART.md"
check_file "PROJECT_STRUCTURE.md"
check_file "Makefile"
check_file ".gitignore"
echo ""

echo "=============================================="
echo -e "Results: ${GREEN}${PASSED} passed${NC}, ${RED}${FAILED} failed${NC}"
echo ""

if [ $FAILED -eq 0 ]; then
    echo -e "${GREEN}✓ All checks passed!${NC}"
    echo ""
    echo "🚀 Next Steps:"
    echo "   1. Install dependencies:"
    echo "      cd frontend && npm install"
    echo "      cd ../backend && go mod download"
    echo ""
    echo "   2. Start the project:"
    echo "      docker-compose up"
    echo ""
    echo "   3. Visit http://localhost:3000"
    echo ""
    echo "For more info, see QUICKSTART.md"
else
    echo -e "${RED}✗ Some files are missing${NC}"
    echo "Please check the setup instructions"
fi

