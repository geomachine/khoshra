class KeyValueApp {
    constructor() {
        // Use relative API URLs since frontend and backend are served from same origin
        this.apiUrl = '/api';
        this.isLoggedIn = false;
        this.init();
    }

    init() {
        this.bindEvents();
        this.checkLoginStatus();
    }

    bindEvents() {
        // Login form
        document.getElementById('loginForm').addEventListener('submit', (e) => {
            e.preventDefault();
            this.handleLogin();
        });

        // Add form
        document.getElementById('addForm').addEventListener('submit', (e) => {
            e.preventDefault();
            this.handleAddKeyValue();
        });

        // Logout button
        document.getElementById('logoutBtn').addEventListener('click', () => {
            this.handleLogout();
        });
    }

    checkLoginStatus() {
        // Check if user is already logged in (simple session check)
        const isLoggedIn = sessionStorage.getItem('isLoggedIn');
        if (isLoggedIn === 'true') {
            this.showDashboard();
        } else {
            this.showLogin();
        }
    }

    async handleLogin() {
        const username = document.getElementById('username').value;
        const password = document.getElementById('password').value;
        const errorDiv = document.getElementById('loginError');

        try {
            const response = await fetch(`${this.apiUrl}/login`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ username, password }),
            });

            const data = await response.json();

            if (response.ok && data.success) {
                sessionStorage.setItem('isLoggedIn', 'true');
                this.showDashboard();
                errorDiv.textContent = '';
            } else {
                errorDiv.textContent = data.error || 'Login failed';
            }
        } catch (error) {
            errorDiv.textContent = 'Connection error. Please try again.';
            console.error('Login error:', error);
        }
    }

    handleLogout() {
        sessionStorage.removeItem('isLoggedIn');
        this.showLogin();
        // Clear form fields
        document.getElementById('username').value = '';
        document.getElementById('password').value = '';
    }

    showLogin() {
        document.getElementById('loginPage').classList.remove('hidden');
        document.getElementById('dashboardPage').classList.add('hidden');
        this.isLoggedIn = false;
    }

    showDashboard() {
        document.getElementById('loginPage').classList.add('hidden');
        document.getElementById('dashboardPage').classList.remove('hidden');
        this.isLoggedIn = true;
        this.loadData();
    }

    async loadData() {
        try {
            const response = await fetch(`${this.apiUrl}/store`);
            const data = await response.json();
            this.renderTable(data.data || []);
        } catch (error) {
            console.error('Error loading data:', error);
            this.showError('Failed to load data');
        }
    }

    async handleAddKeyValue() {
        const key = document.getElementById('newKey').value.trim();
        const value = document.getElementById('newValue').value.trim();

        if (!key || !value) {
            alert('Both key and value are required');
            return;
        }

        try {
            const response = await fetch(`${this.apiUrl}/store`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ key, value }),
            });

            if (response.ok) {
                document.getElementById('newKey').value = '';
                document.getElementById('newValue').value = '';
                this.loadData(); // Refresh the table
            } else {
                const error = await response.text();
                alert('Error adding key-value pair: ' + error);
            }
        } catch (error) {
            console.error('Error adding key-value pair:', error);
            alert('Failed to add key-value pair');
        }
    }

    async handleDeleteKey(key) {
        if (!confirm(`Are you sure you want to delete the key "${key}"?`)) {
            return;
        }

        try {
            const response = await fetch(`${this.apiUrl}/store/${encodeURIComponent(key)}`, {
                method: 'DELETE',
            });

            if (response.ok) {
                this.loadData(); // Refresh the table
            } else {
                const error = await response.text();
                alert('Error deleting key: ' + error);
            }
        } catch (error) {
            console.error('Error deleting key:', error);
            alert('Failed to delete key');
        }
    }

    renderTable(data) {
        const tableBody = document.getElementById('tableBody');
        const noDataDiv = document.getElementById('noData');
        const table = document.getElementById('dataTable');

        if (!data || data.length === 0) {
            table.classList.add('hidden');
            noDataDiv.classList.remove('hidden');
            return;
        }

        table.classList.remove('hidden');
        noDataDiv.classList.add('hidden');

        tableBody.innerHTML = '';
        
        data.forEach(item => {
            const row = document.createElement('tr');
            row.innerHTML = `
                <td>${this.escapeHtml(item.key)}</td>
                <td>${this.escapeHtml(item.value)}</td>
                <td>
                    <button class="delete-btn" onclick="app.handleDeleteKey('${this.escapeHtml(item.key)}')">
                        Delete
                    </button>
                </td>
            `;
            tableBody.appendChild(row);
        });
    }

    escapeHtml(text) {
        const div = document.createElement('div');
        div.textContent = text;
        return div.innerHTML;
    }

    showError(message) {
        alert(message);
    }
}

// Initialize the app
const app = new KeyValueApp();