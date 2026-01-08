class KeyValueApp {
    constructor() {
        this.apiUrl = '/api';
        this.isLoggedIn = false;
        this.currentTab = 'kv';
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

        // Logout button
        document.getElementById('logoutBtn').addEventListener('click', () => {
            this.handleLogout();
        });

        // Navigation Tabs
        document.querySelectorAll('.nav-btn').forEach(btn => {
            btn.addEventListener('click', (e) => {
                this.switchTab(e.target.dataset.tab);
            });
        });

        // --- Key-Value Events ---
        document.getElementById('addForm').addEventListener('submit', (e) => {
            e.preventDefault();
            this.handleAddKeyValue();
        });

        // --- File Events ---
        document.getElementById('uploadFileForm').addEventListener('submit', (e) => {
            e.preventDefault();
            this.handleUploadFile();
        });

        // --- Image Events ---
        document.getElementById('uploadImageForm').addEventListener('submit', (e) => {
            e.preventDefault();
            this.handleUploadImage();
        });

        // --- Snippet Events ---
        document.getElementById('addSnippetForm').addEventListener('submit', (e) => {
            e.preventDefault();
            this.handleAddSnippet();
        });
    }

    checkLoginStatus() {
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
                headers: { 'Content-Type': 'application/json' },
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
        this.switchTab('kv'); // Default tab
    }

    switchTab(tabName) {
        this.currentTab = tabName;

        // Update nav buttons
        document.querySelectorAll('.nav-btn').forEach(btn => {
            if (btn.dataset.tab === tabName) {
                btn.classList.add('active');
            } else {
                btn.classList.remove('active');
            }
        });

        // Show/Hide sections
        document.querySelectorAll('.tab-content').forEach(section => {
            section.classList.add('hidden');
            section.classList.remove('active');
        });

        const activeSection = document.getElementById(`${tabName}Section`);
        if (activeSection) {
            activeSection.classList.remove('hidden');
            activeSection.classList.add('active');
        }

        // Load data for the active tab
        this.loadTabData(tabName);
    }

    loadTabData(tabName) {
        switch (tabName) {
            case 'kv':
                this.loadKeyValueData();
                break;
            case 'files':
                this.loadFiles();
                break;
            case 'images':
                this.loadImages();
                break;
            case 'snippets':
                this.loadSnippets();
                break;
        }
    }

    // --- Key Value Logic ---
    async loadKeyValueData() {
        try {
            const response = await fetch(`${this.apiUrl}/store`);
            const data = await response.json();
            this.renderTable(data.data || []);
        } catch (error) {
            console.error('Error loading data:', error);
        }
    }

    async handleAddKeyValue() {
        const key = document.getElementById('newKey').value.trim();
        const value = document.getElementById('newValue').value.trim();

        if (!key || !value) return alert('Both key and value are required');

        try {
            const response = await fetch(`${this.apiUrl}/store`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ key, value }),
            });

            if (response.ok) {
                document.getElementById('newKey').value = '';
                document.getElementById('newValue').value = '';
                this.loadKeyValueData();
            } else {
                alert('Error adding key-value pair');
            }
        } catch (error) {
            alert('Failed to add key-value pair');
        }
    }

    async handleDeleteKey(key) {
        if (!confirm(`Delete key "${key}"?`)) return;
        try {
            const response = await fetch(`${this.apiUrl}/store/${encodeURIComponent(key)}`, { method: 'DELETE' });
            if (response.ok) this.loadKeyValueData();
            else alert('Error deleting key');
        } catch (error) {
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
                <td><button class="delete-btn" onclick="app.handleDeleteKey('${this.escapeHtml(item.key)}')">Delete</button></td>
            `;
            tableBody.appendChild(row);
        });
    }

    // --- Files Logic ---
    async loadFiles() {
        const list = document.getElementById('fileList');
        list.innerHTML = 'Loading...';
        try {
            const response = await fetch(`${this.apiUrl}/files`);
            const files = await response.json();

            list.innerHTML = '';
            if (!files || files.length === 0) {
                list.innerHTML = '<li>No files uploaded</li>';
                return;
            }

            files.forEach(file => {
                const li = document.createElement('li');
                li.innerHTML = `
                    <a href="/files/${file}" target="_blank" class="file-link">${file}</a>
                    <button class="delete-btn sm" onclick="app.handleDeleteFile('${file}')">Delete</button>
                `;
                list.appendChild(li);
            });
        } catch (e) {
            list.innerHTML = 'Error loading files';
        }
    }

    async handleUploadFile() {
        const input = document.getElementById('fileInput');
        const file = input.files[0];
        if (!file) return;

        const formData = new FormData();
        formData.append('file', file);

        try {
            const response = await fetch(`${this.apiUrl}/files`, { method: 'POST', body: formData });
            if (response.ok) {
                input.value = '';
                this.loadFiles();
            } else {
                alert('Upload failed');
            }
        } catch (e) {
            alert('Error uploading file');
        }
    }

    async handleDeleteFile(filename) {
        if (!confirm(`Delete file "${filename}"?`)) return;
        try {
            await fetch(`${this.apiUrl}/files/${filename}`, { method: 'DELETE' });
            this.loadFiles();
        } catch (e) {
            alert('Delete failed');
        }
    }

    // --- Images Logic ---
    async loadImages() {
        const gallery = document.getElementById('imageGallery');
        gallery.innerHTML = 'Loading...';
        try {
            const response = await fetch(`${this.apiUrl}/images`);
            const images = await response.json();

            gallery.innerHTML = '';
            if (!images || images.length === 0) {
                gallery.innerHTML = '<p>No images uploaded</p>';
                return;
            }

            images.forEach(img => {
                const div = document.createElement('div');
                div.className = 'gallery-item';
                div.innerHTML = `
                    <div class="img-wrapper">
                        <img src="/images/${img}" alt="${img}">
                    </div>
                    <div class="img-actions">
                        <span>${img}</span>
                        <button class="delete-btn sm" onclick="app.handleDeleteImage('${img}')">Delete</button>
                    </div>
                `;
                gallery.appendChild(div);
            });
        } catch (e) {
            gallery.innerHTML = 'Error loading images';
        }
    }

    async handleUploadImage() {
        const input = document.getElementById('imageInput');
        const file = input.files[0];
        if (!file) return;

        const formData = new FormData();
        formData.append('file', file);

        try {
            const response = await fetch(`${this.apiUrl}/images`, { method: 'POST', body: formData });
            if (response.ok) {
                input.value = '';
                this.loadImages();
            } else {
                alert('Upload failed');
            }
        } catch (e) {
            alert('Error uploading image');
        }
    }

    async handleDeleteImage(filename) {
        if (!confirm(`Delete image "${filename}"?`)) return;
        try {
            await fetch(`${this.apiUrl}/images/${filename}`, { method: 'DELETE' });
            this.loadImages();
        } catch (e) {
            alert('Delete failed');
        }
    }

    // --- Snippets Logic ---
    async loadSnippets() {
        const list = document.getElementById('snippetList');
        list.innerHTML = 'Loading...';
        try {
            const response = await fetch(`${this.apiUrl}/snippets`);
            const snippets = await response.json();

            list.innerHTML = '';
            if (!snippets || snippets.length === 0) {
                list.innerHTML = '<p>No snippets saved</p>';
                return;
            }

            snippets.forEach(s => {
                const div = document.createElement('div');
                div.className = 'snippet-item';
                div.innerHTML = `
                    <div class="snippet-header">
                        <h4>${this.escapeHtml(s.title)}</h4>
                        <button class="delete-btn sm" onclick="app.handleDeleteSnippet('${s.id}')">Delete</button>
                    </div>
                    <pre><code>${this.escapeHtml(s.code)}</code></pre>
                `;
                list.appendChild(div);
            });
        } catch (e) {
            list.innerHTML = 'Error loading snippets';
        }
    }

    async handleAddSnippet() {
        const title = document.getElementById('snippetTitle').value;
        const code = document.getElementById('snippetCode').value;

        if (!title || !code) return;

        try {
            const response = await fetch(`${this.apiUrl}/snippets`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ title, code })
            });

            if (response.ok) {
                document.getElementById('snippetTitle').value = '';
                document.getElementById('snippetCode').value = '';
                this.loadSnippets();
            } else {
                alert('Failed to save snippet');
            }
        } catch (e) {
            alert('Error saving snippet');
        }
    }

    async handleDeleteSnippet(id) {
        if (!confirm('Delete this snippet?')) return;
        try {
            await fetch(`${this.apiUrl}/snippets/${id}`, { method: 'DELETE' });
            this.loadSnippets();
        } catch (e) {
            alert('Delete failed');
        }
    }

    escapeHtml(text) {
        const div = document.createElement('div');
        div.textContent = text;
        return div.innerHTML;
    }
}

// Initialize the app
const app = new KeyValueApp();