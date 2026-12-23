# Bavoo Taxi — Complete Feature Catalog

All features defined in the product brief are catalogued below with their owning service and implementation phase.

## 1. Passenger Features

| Feature | Owning Service(s) | Phase |
|---|---|---|
| Phone Authentication (OTP) | `identity-service` | **Foundation + Vertical Slice** |
| Passenger Profile | `passenger-service` | **Foundation + Vertical Slice** |
| Pickup Selection (GPS / Map) | `location-service`, `frontend` | **Foundation + Vertical Slice** |
| Destination Selection | `location-service`, `frontend` | **Foundation + Vertical Slice** |
| Precise Pickup Points (POIs/Entrances) | `location-service` | Foundation Schema + Phase 2 |
| Fare Estimate & Quote | `pricing-service` | **Foundation + Vertical Slice** |
| Service Selection | `pricing-service` | **Foundation + Vertical Slice** |
| Driver Information (Name, Rating, Vehicle, Plate) | `driver-service`, `ride-service` | **Foundation + Vertical Slice** |
| Driver ETA | `location-service`, `ride-service` | **Foundation + Vertical Slice** |
| Live Tracking | `location-service`, `ride-service` | **Foundation + Vertical Slice** |
| Communication (In-App Chat & Calling) | `notification-service` / Comms | Phase 2 |
| Destination Change | `ride-service`, `pricing-service` | Phase 2 |
| Multiple Stops | `ride-service` | Foundation Schema + Phase 2 |
| Scheduled Rides | `ride-service` | Foundation Schema + Phase 2 |
| Payments (Cash / Electronic) | `payment-wallet-service` | **Foundation + Vertical Slice** |
| Internal Taxi Wallet | `payment-wallet-service` | **Foundation + Vertical Slice** |
| Promotions / Discount Codes | `pricing-service` | Foundation Schema + Phase 2 |
| Ride History | `ride-service` | **Foundation + Vertical Slice** |
| Ride Receipt | `ride-service`, `payment-wallet-service` | **Foundation + Vertical Slice** |
| Rating & Feedback | `ride-service` | Foundation Schema + Phase 2 |
| Complaint | `operations-service` | Foundation Schema + Phase 2 |
| Trip Sharing (Trusted Contacts) | `passenger-service`, `ride-service` | Phase 2 |
| Safety & Emergency SOS | `operations-service`, `passenger-service` | Foundation Schema + Phase 2 |
| Travel Preferences | `passenger-service` | Foundation Schema + Phase 2 |
| Accessibility Preferences | `passenger-service` | Foundation Schema + Phase 2 |

## 2. Driver Features

| Feature | Owning Service(s) | Phase |
|---|---|---|
| Driver Registration & Application | `driver-service` | **Foundation + Vertical Slice (Seeded/API)** |
| Document Submission | `driver-service` | Foundation Schema + Phase 2 |
| Verification & Approval | `driver-service` (`driver_onboarding_agent`) | **Foundation + API** |
| Driver Profile & Vehicle Management | `driver-service` | **Foundation + Vertical Slice** |
| Payout Information | `driver-service` | Foundation Schema + Phase 2 |
| Online / Offline Availability | `driver-service`, `location-service` | **Foundation + Vertical Slice** |
| Ride Offers & Accept / Reject | `dispatch-service` | **Foundation + Vertical Slice** |
| Offer Details (Pickup, Dest, Dist, Fare) | `dispatch-service` | **Foundation + Vertical Slice** |
| Navigation Link / Route | `location-service`, `frontend` | **Foundation + Vertical Slice** |
| Arrival, Start Ride, Complete Ride | `ride-service` | **Foundation + Vertical Slice** |
| Stop Management & Destination Change | `ride-service` | Phase 2 |
| Next Ride Assignment | `dispatch-service` | Phase 3 |
| Preferred Destination & Request Filters | `driver-service`, `dispatch-service` | Phase 3 |
| Earnings, Commission, Settlements | `payment-wallet-service` | **Foundation + Vertical Slice (Ledger/Commission)** |
| Performance & Incentives | `driver-service` | Phase 3 |
| Ratings | `ride-service` | Phase 2 |
| Support & Emergency | `operations-service` | Foundation Schema + Phase 2 |
