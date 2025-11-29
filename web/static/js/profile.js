// Get current logged in user
function getCurrentUser() {
    const data = localStorage.getItem('currentUser');
    return data ? JSON.parse(data) : null;
}

// Load profile
function loadProfile() {
    const user = getCurrentUser();
    
    if (!user) {
        window.location.href = '/login';
        return;
    }

    document.getElementById('userName').textContent = user.username;
    document.getElementById('displayUsername').textContent = user.username;
    document.getElementById('displayEmail').textContent = user.email;
    
    const initials = user.username.substring(0, 2).toUpperCase();
    document.getElementById('avatarText').textContent = initials;

    document.getElementById('gamesPlayed').textContent = user.stats.totalGames || 0;
    document.getElementById('gamesWon').textContent = user.stats.wins || 0;
    document.getElementById('winRate').textContent = (user.stats.winRate || 0).toFixed(0) + '%';

    const createdDate = new Date(user.createdAt);
    document.querySelector('.profile-status').textContent = 
        `Member since ${createdDate.toLocaleDateString('en-US', { year: 'numeric', month: 'long' })}`;
}

// Open edit modal
function openEditModal() {
    const user = getCurrentUser();
    document.getElementById('editName').value = user.username;
    document.getElementById('editEmail').value = user.email;
    document.getElementById('editModal').style.display = 'flex';
}

// Close modal
function closeEditModal() {
    document.getElementById('editModal').style.display = 'none';
}

// Save profile
async function saveProfile() {
    const user = getCurrentUser();
    const newEmail = document.getElementById('editEmail').value.trim();

    if (!newEmail) {
        alert('Email is required');
        return;
    }

    user.email = newEmail;
    localStorage.setItem('currentUser', JSON.stringify(user));
    document.getElementById('displayEmail').textContent = newEmail;
    closeEditModal();
    alert('Profile updated successfully!');
}

// Change avatar color
function changeAvatar() {
    const colors = ['#ea66a1', '#667eea', '#f093fb', '#4facfe', '#43e97b', '#fa709a'];
    const randomColor = colors[Math.floor(Math.random() * colors.length)];
    const darkerColor = adjustColor(randomColor, -20);
    document.querySelector('.profile-avatar').style.background = 
        `linear-gradient(135deg, ${randomColor} 0%, ${darkerColor} 100%)`;
}

// Adjust color
function adjustColor(color, amount) {
    return '#' + color.replace(/^#/, '').replace(/../g, 
        c => ('0' + Math.min(255, Math.max(0, parseInt(c, 16) + amount)).toString(16)).substr(-2));
}

// View stats
function viewStats() {
    const user = getCurrentUser();
    const stats = user.stats;
    
    alert(`📊 Detailed Statistics

🎮 Games played: ${stats.totalGames || 0}
✅ Wins: ${stats.wins || 0}
❌ Losses: ${stats.losses || 0}
🤝 Draws: ${stats.draws || 0}
📈 Win Rate: ${(stats.winRate || 0).toFixed(2)}%`);
}

// Logout
function logout() {
    if (confirm('Are you sure you want to logout?')) {
        localStorage.removeItem('currentUser');
        window.location.href = '/logout';
    }
}

// Refresh profile from server
async function refreshProfile() {
    const user = getCurrentUser();
    if (!user) return;

    try {
        const response = await fetch(`/api/profile?username=${user.username}`);
        const data = await response.json();

        if (data.success) {
            localStorage.setItem('currentUser', JSON.stringify(data.data));
            loadProfile();
            console.log('🔄 Profile refreshed');
        }
    } catch (error) {
        console.error('Refresh error:', error);
    }
}

// Close modal on outside click
window.onclick = function(event) {
    const modal = document.getElementById('editModal');
    if (event.target === modal) closeEditModal();
}

// Initialize
document.addEventListener('DOMContentLoaded', function() {
    console.log('🚀 Profile.js initialized');
    loadProfile();
    
    // Auto-refresh every 5 seconds to catch updates
    setInterval(refreshProfile, 5000);
});