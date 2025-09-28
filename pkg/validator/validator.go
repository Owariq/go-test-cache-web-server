package validator

import (
    "errors"
    "regexp"
    "unicode"
)

var (
    ErrLoginTooShort      = errors.New("login must be at least 8 characters")
    ErrLoginInvalidChars  = errors.New("login must contain only latin letters and digits")
    ErrPasswordTooShort   = errors.New("password must be at least 8 characters")
    ErrPasswordNoUpper    = errors.New("password must contain at least one uppercase letter")
    ErrPasswordNoLower    = errors.New("password must contain at least one lowercase letter")
    ErrPasswordNoDigit    = errors.New("password must contain at least one digit")
    ErrPasswordNoSpecial  = errors.New("password must contain at least one special character")
)

func ValidateLogin(login string) error {
    if len(login) < 8 {
        return ErrLoginTooShort
    }
    
    matched, _ := regexp.MatchString("^[a-zA-Z0-9]+$", login)
    if !matched {
        return ErrLoginInvalidChars
    }
    
    return nil
}

func ValidatePassword(password string) error {
    if len(password) < 8 {
        return ErrPasswordTooShort
    }
    
    var (
        hasUpper   = false
        hasLower   = false
        hasDigit   = false
        hasSpecial = false
    )
    
    for _, char := range password {
        switch {
        case unicode.IsUpper(char):
            hasUpper = true
        case unicode.IsLower(char):
            hasLower = true
        case unicode.IsDigit(char):
            hasDigit = true
        case unicode.IsPunct(char) || unicode.IsSymbol(char):
            hasSpecial = true
        }
    }
    
    if !hasUpper {
        return ErrPasswordNoUpper
    }
    if !hasLower {
        return ErrPasswordNoLower
    }
    if !hasDigit {
        return ErrPasswordNoDigit
    }
    if !hasSpecial {
        return ErrPasswordNoSpecial
    }
    
    return nil
}