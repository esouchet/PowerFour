// Get current logged in user
function getCurrentUser() {
    const data = localStorage.getItem('currentUser');
    return data ? JSON.parse(data) : null;
}

// Get cookie value
function getCookie(name) {
    const value = `; ${document.cookie}`;
    const parts = value.split(`; ${name}=`);
    if (parts.length === 2) return parts.pop().split(';').shift();
}

// Sync localStorage with session cookie on load
async function syncUserSession() {
    const sessionCookie = getCookie('session');
    const currentUser = getCurrentUser();
    
    // If we have a session cookie but no localStorage, sync it
    if (sessionCookie && !currentUser) {
        try {
            const response = await fetch(`/api/profile?username=${sessionCookie}`);
            const data = await response.json();
            if (data.success) {
                localStorage.setItem('currentUser', JSON.stringify(data.data));
                console.log('✅ Session synced from cookie');
                return true;
            }
        } catch (error) {
            console.error('Sync error:', error);
        }
    }
    
    // If we have localStorage, we're good
    if (currentUser) {
        return true;
    }
    
    // No session at all
    return false;
}

// Check if user is authenticated
function checkAuth() {
    const user = getCurrentUser();
    if (!user) {
        window.location.href = '/login';
    }
}

// Refresh user data from server
async function refreshUserData() {
    const user = getCurrentUser();
    if (!user) return;

    try {
        const response = await fetch(`/api/profile?username=${user.username}`);
        const data = await response.json();
        if (data.success) {
            localStorage.setItem('currentUser', JSON.stringify(data.data));
            console.log('🔄 User data refreshed:', data.data.stats);
        }
    } catch (error) {
        console.error('Refresh error:', error);
    }
}

// Display notification
function showNotification(message) {
    console.log('📢 Showing notification:', message);
    
    const notification = document.createElement('div');
    notification.textContent = message;
    notification.style.cssText = `
        position: fixed;
        top: 20px;
        right: 20px;
        background: linear-gradient(135deg, #4CAF50 0%, #45a049 100%);
        color: white;
        padding: 15px 25px;
        border-radius: 10px;
        box-shadow: 0 4px 12px rgba(0,0,0,0.3);
        z-index: 999999;
        font-weight: 600;
        font-size: 16px;
        animation: slideIn 0.3s ease;
    `;
    
    document.body.appendChild(notification);
    
    setTimeout(() => {
        notification.style.animation = 'slideOut 0.3s ease';
        setTimeout(() => notification.remove(), 300);
    }, 3000);
}

// Delete cookie
function deleteCookie(name) {
    document.cookie = name + '=; Path=/; Expires=Thu, 01 Jan 1970 00:00:01 GMT;';
}

// Check if game was just saved
async function checkForGameSave() {
    if (getCookie('gameJustSaved') === 'true') {
        console.log('✅ Game saved detected!');
        
        // Delete cookie immediately
        deleteCookie('gameJustSaved');
        
        // Refresh user data
        await refreshUserData();
        
        // Show notification
        showNotification('Stats updated! 📊');
    }
}

// Initialize
document.addEventListener('DOMContentLoaded', async function() {
    console.log('🚀 Board.js initialized');
    
    // Sync session first (handles cookie without localStorage)
    await syncUserSession();
    
    // Then check authentication
    checkAuth();
    
    // Check for saved game immediately
    checkForGameSave();
    
    // Check periodically (every 300ms for faster detection)
    setInterval(checkForGameSave, 300);
});

// Add CSS animations
const style = document.createElement('style');
style.textContent = `
    @keyframes slideIn {
        from { transform: translateX(400px); opacity: 0; }
        to { transform: translateX(0); opacity: 1; }
    }
    @keyframes slideOut {
        from { transform: translateX(0); opacity: 1; }
        to { transform: translateX(400px); opacity: 0; }
    }
`;
document.head.appendChild(style);