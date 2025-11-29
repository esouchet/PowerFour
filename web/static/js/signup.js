// Display error message
function showError(message) {
    const errorDiv = document.getElementById('errorMessage');
    errorDiv.textContent = message;
    errorDiv.style.display = 'block';
    errorDiv.style.backgroundColor = '#fee2e2';
    errorDiv.style.color = '#dc2626';
}

// Display success message
function showSuccess(message) {
    const errorDiv = document.getElementById('errorMessage');
    errorDiv.textContent = message;
    errorDiv.style.display = 'block';
    errorDiv.style.backgroundColor = '#d1fae5';
    errorDiv.style.color = '#065f46';
}

// Hide message
function hideError() {
    const errorDiv = document.getElementById('errorMessage');
    errorDiv.style.display = 'none';
}

// Email validation
function isValidEmail(email) {
    const re = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
    return re.test(email);
}

// Save logged in user
function saveCurrentUser(user) {
    localStorage.setItem('currentUser', JSON.stringify(user));
}

// Client-side validation
function validateSignupInputs(username, email, password, confirmPassword) {
    if (username.length < 3) {
        showError('Username must contain at least 3 characters');
        return false;
    }
    if (username.length > 20) {
        showError('Username cannot exceed 20 characters');
        return false;
    }
    if (!isValidEmail(email)) {
        showError('Please enter a valid email address');
        return false;
    }
    if (password.length < 4) {
        showError('Password must contain at least 4 characters');
        return false;
    }
    if (password.length > 50) {
        showError('Password cannot exceed 50 characters');
        return false;
    }
    if (password !== confirmPassword) {
        showError('Passwords do not match');
        return false;
    }
    return true;
}

// Handle signup API call
async function performSignup(username, email, password, submitBtn, originalText) {
    try {
        const response = await fetch('/api/signup', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ username, email, password })
        });
        const data = await response.json();
        if (data.success) {
            showSuccess('Account created successfully! Redirecting...');
            saveCurrentUser(data.data);
            setTimeout(() => { window.location.href = '/board'; }, 1500);
        } else {
            showError(data.message);
            submitBtn.disabled = false;
            submitBtn.textContent = originalText;
        }
    } catch (error) {
        console.error('Error:', error);
        showError('Server connection error');
        submitBtn.disabled = false;
        submitBtn.textContent = originalText;
    }
}

// Form validation
document.addEventListener('DOMContentLoaded', function() {
    const form = document.getElementById('signupForm');
    const usernameInput = document.getElementById('username');
    const emailInput = document.getElementById('email');
    const passwordInput = document.getElementById('password');
    const confirmPasswordInput = document.getElementById('confirmPassword');

    // Hide error when user types
    [usernameInput, emailInput, passwordInput, confirmPasswordInput].forEach(input => {
        input.addEventListener('input', hideError);
    });

    // Handle form submission
    form.addEventListener('submit', async function(e) {
        e.preventDefault();
        const username = usernameInput.value.trim();
        const email = emailInput.value.trim();
        const password = passwordInput.value.trim();
        const confirmPassword = confirmPasswordInput.value.trim();

        if (!validateSignupInputs(username, email, password, confirmPassword)) return;

        // Disable button during request
        const submitBtn = form.querySelector('button[type="submit"]');
        const originalText = submitBtn.textContent;
        submitBtn.disabled = true;
        submitBtn.textContent = 'Creating...';

        // Send request to server
        await performSignup(username, email, password, submitBtn, originalText);
    });
});