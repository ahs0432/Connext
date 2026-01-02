// Connext - Static JavaScript

// API Helper
const API = {
    baseUrl: '/api/v1',
    
    getToken() {
        return localStorage.getItem('token');
    },
    
    async request(endpoint, method = 'GET', body = null) {
        const options = {
            method,
            headers: {
                'Authorization': `Bearer ${this.getToken()}`,
                'Content-Type': 'application/json',
            },
        };
        
        if (body) {
            options.body = JSON.stringify(body);
        }
        
        const response = await fetch(`${this.baseUrl}${endpoint}`, options);
        
        if (response.status === 401) {
            window.location.href = '/login';
            return null;
        }
        
        return response.json();
    },
    
    get(endpoint) {
        return this.request(endpoint, 'GET');
    },
    
    post(endpoint, body) {
        return this.request(endpoint, 'POST', body);
    },
    
    put(endpoint, body) {
        return this.request(endpoint, 'PUT', body);
    },
    
    delete(endpoint) {
        return this.request(endpoint, 'DELETE');
    }
};

// Notification helper
const Notify = {
    success(message) {
        this.show(message, 'success');
    },
    
    error(message) {
        this.show(message, 'error');
    },
    
    warning(message) {
        this.show(message, 'warning');
    },
    
    show(message, type = 'info') {
        // Simple alert for now, can be replaced with toast library
        alert(message);
    }
};

// Utility functions
function formatDate(dateString) {
    return new Date(dateString).toLocaleString('ko-KR');
}

function formatBytes(bytes) {
    if (bytes === 0) return '0 Bytes';
    const k = 1024;
    const sizes = ['Bytes', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
}

function formatDuration(seconds) {
    const hours = Math.floor(seconds / 3600);
    const minutes = Math.floor((seconds % 3600) / 60);
    const secs = Math.floor(seconds % 60);
    
    if (hours > 0) {
        return `${hours}h ${minutes}m ${secs}s`;
    } else if (minutes > 0) {
        return `${minutes}m ${secs}s`;
    } else {
        return `${secs}s`;
    }
}
