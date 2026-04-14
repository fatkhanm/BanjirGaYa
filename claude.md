# BanjirGaYa.id — Claude Knowledge Base (Full System)

---

## 🧠 Product Overview

BanjirGaYa.id is a web application that analyzes flood risk for properties in Jabodetabek using:

- Government datasets
- Historical flood maps
- Geospatial analysis
- News-based flood detection

Users can:
- Paste property URL OR input address
- Get flood risk score (0–100)
- View explanation and map

---

## 💰 Business Model

- First request: FREE (no login)
- Next requests: Paid

Price:
- Rp15.000 – Rp30.000 per analysis

---

## 🏗️ TECH STACK (IMPORTANT)

### 🌐 Frontend

- Framework: Next.js (App Router)
- Deployment: :contentReference[oaicite:0]{index=0}
- Styling: Tailwind CSS
- UI Components: shadcn/ui
- Map:
  - Mapbox GL JS OR Leaflet

---

### ⚙️ Backend (Core API)

- Language: Golang
- Framework: Gin
- Architecture:
  - REST API
  - Modular services

---

### 🧠 Data & Geospatial

- Database: PostgreSQL
- Extensions: PostGIS (CRITICAL)

Used for:
- Spatial queries
- Distance calculations
- Polygon intersections

---

### 🚀 Backend Hosting

Options:
- :contentReference[oaicite:1]{index=1} (recommended for MVP)
- :contentReference[oaicite:2]{index=2}

---

### 🗄️ Database Hosting

- :contentReference[oaicite:3]{index=3} (Postgres + PostGIS)
- OR :contentReference[oaicite:4]{index=4}

---

### 💳 Payment Integration

- :contentReference[oaicite:5]{index=5}
- :contentReference[oaicite:6]{index=6}

---

### 🤖 AI Layer

- LLM API (OpenAI or equivalent)
- Used for:
  - Explanation generation
  - News parsing (future)

---

### 🕷️ Scraper

- Language: Golang
- Libraries:
  - net/http
  - goquery
  - Playwright (optional for JS-heavy sites)

---

### ⚡ Caching

- Redis (optional but recommended)

Used for:
- geocoding cache
- repeated queries

---

## 🌊 DATA SOURCES

### 1. Jakarta Flood Dashboard

https://pantaubanjir.jakarta.go.id/dasbor-skenario-banjir

Usage:
- Flood scenarios
- Risk zones

---

### 2. InaRISK (BNPB)

https://inarisk.bnpb.go.id/

Usage:
- Baseline flood risk classification

---

### 3. Historical Flood Map

https://pantaubanjir.jakarta.go.id/peta-informasi-banjir

Usage:
- 10-year flood history

---

### 4. News-Based Flood Detection

Sources:
- Indonesian news websites

Pipeline:
1. Scrape news
2. Extract location
3. Geocode → coordinates
4. Store as flood events

---

## 🧠 DATA FUSION LOGIC

Flood risk is calculated from:

- Elevation
- River distance
- Historical flood data
- InaRISK baseline
- Rainfall
- News-based events

---

## 📊 SCORING MODEL

risk_score =
  elevation (25%) +
  river_distance (15%) +
  historical_flood (25%) +
  inarisk (15%) +
  rainfall (10%) +
  news_events (10%)

---

## 🗺️ GIS RULES

- All data must be:
  - Point (lat/lng)
  - OR polygon

Use PostGIS for:
- ST_Distance
- ST_Within
- ST_Intersects

---

## 🧾 DATABASE SCHEMA

### flood_events
- id
- lat
- lng
- date
- source (government/news)
- severity

---

### flood_zones
- id
- polygon
- risk_level

---

### inarisk_zones
- id
- polygon
- risk_score

---

### usage_tracking
- id
- ip_address
- request_count
- last_request_at

---

### payments
- id
- session_id
- amount
- status
- created_at

---

## 🔐 USAGE LOGIC

- First request → free (controlable by config on banckend)
- Next requests → require payment

Tracking:
- IP address
- cookies

---

## 🖥️ FRONTEND STRUCTURE
Base UI already created on vercel app here https://v0.app/chat/flood-risk-app-i6RoXiAsU0v?ref=XP9WKJ but not integreted yet with the backend

### Pages

1. Home
- Input field
- CTA

2. Result Page
- Map (left)
- Risk panel (right)

3. Paywall Modal

---

## 🎨 UI RULES

- Clean, modern, minimal
- Color:
  - Red → High risk
  - Yellow → Medium
  - Green → Low

- Focus:
  - Trust
  - Clarity
  - Explanation

---

## 🤖 AI ROLE

Generate:

- Explanation (max 3 sentences)
- Warning
- Recommendation

---

## ⚠️ DATA PRIORITY

1. Government data (highest)
2. Historical data
3. News data (supporting)

---

## 🚫 CONSTRAINTS

- Do NOT overengineer MVP
- Do NOT require login initially
- Do NOT rely on one data source
- Always explain results

---

## 🎯 FINAL GOAL

Build the most trusted flood risk analysis tool in Indonesia by combining:

- official data
- historical insight
- real-world signals