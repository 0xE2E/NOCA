#!/bin/sh
# SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
# SPDX-License-Identifier: Apache-2.0

# Fetch immutable index paths and retry a complete refresh during mirror syncs.
# Never continue with an incomplete update or disable index verification.
set -eu
attempt=1
while ! apt-get -o Acquire::By-Hash=force -o Acquire::Retries=3 \
    -o APT::Update::Error-Mode=any update; do
    if [ "$attempt" -ge 3 ]; then
        echo "APT index refresh failed after $attempt attempts" >&2
        exit 1
    fi
    echo "APT index refresh failed; retrying (attempt $((attempt + 1))/3)" >&2
    sleep "$((attempt * 5))"
    attempt=$((attempt + 1))
done
