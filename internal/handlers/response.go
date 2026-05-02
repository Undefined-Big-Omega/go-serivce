package handlers

import "bank-api/pkg/apierr"

// Re-export for handler convenience
var writeJSON = apierr.RespondJSON
var writeError = apierr.RespondError
