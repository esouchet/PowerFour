// Display error message
function showError(message) {
    const errorDiv = document.getElementById('errorMessage');
    errorDiv.textContent = message;
    errorDiv.style.display = 'block';
    errorDiv.style.backgroundColor = '#ff4444';
}

// Display success message
function showSuccess(message) {
    const errorDiv = document.getElementById('errorMessage');
    errorDiv.textContent = message;
    errorDiv.style.display = 'block';
    errorDiv.style.backgroundColor = '#4CAF50';
}

// Hide message
function hideError() {
    const errorDiv = document.getElementById('errorMessage');
    errorDiv.style.display = 'none';
}

// Save logged in user
function saveCurrentUser(user) {
    localStorage.setItem('currentUser', JSON.stringify(user));
}

// Get logged in user
function getCurrentUser() {
    const data = localStorage.getItem('currentUser');
    return data ? JSON.parse(data) : null;
}

// Client-side validation
function validateInputs(username, password) {
    if (username.length < 3) {
        showError('Username must contain at least 3 characters');
        return false;
    }
    if (password.length < 4) {
        showError('Password must contain at least 4 characters');
        return false;
    }
    return true;
}

// Handle login API call
async function performLogin(username, password, submitBtn, originalText) {
    try {
        const response = await fetch('/api/login', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ username, password })
        });
        const data = await response.json();
        if (data.success) {
            showSuccess('Login successful! Redirecting...');
            saveCurrentUser(data.data);
            setTimeout(() => { window.location.href = '/board'; }, 1000);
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
    const form = document.querySelector('form');
    const usernameInput = document.getElementById('username');
    const passwordInput = document.getElementById('password');

    // Hide error when user types
    usernameInput.addEventListener('input', hideError);
    passwordInput.addEventListener('input', hideError);

    // Handle form submission
    form.addEventListener('submit', async function(e) {
        e.preventDefault(); // Prevent default submission
        const username = usernameInput.value.trim();
        const password = passwordInput.value.trim();

        if (!validateInputs(username, password)) return false;

        // Disable button during request
        const submitBtn = form.querySelector('button[type="submit"]');
        const originalText = submitBtn.textContent;
        submitBtn.disabled = true;
        submitBtn.textContent = 'Connecting...';

        // Send request to server
        await performLogin(username, password, submitBtn, originalText);
    });

    // Check if there's an error parameter in URL
    const urlParams = new URLSearchParams(window.location.search);
    if (urlParams.get('error') === 'invalid') {
        showError('Invalid credentials');
    }
});