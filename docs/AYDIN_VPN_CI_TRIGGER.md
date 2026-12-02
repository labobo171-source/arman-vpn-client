# AYDIN VPN bridge CI validation

This file records the first CI validation trigger for the AYDIN Android VPN bridge work.

The feature branch is intentionally isolated from `main`. The Android workflow must validate Go socket-protection tests, gomobile bindings, and the Android release APK before this bridge is considered buildable.
