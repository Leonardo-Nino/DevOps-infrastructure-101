// Configuration
const API_URL = 'http://192.168.33.20:8000/metrics'
const REFRESH_INTERVAL = 30000; // 30 seconds

// DOM Elements
const elements = {
    // Server information
    hostname: document.getElementById('hostname'),
    osType: document.getElementById('os-type'),
    architecture: document.getElementById('architecture'),
    cpuCores: document.getElementById('cpu-cores'),
    respondingServer: document.getElementById('responding-server'),

    // CPU
    cpuBar: document.getElementById('cpu-bar'),
    cpuValue: document.getElementById('cpu-value'),

    // Memory
    memoryValue: document.getElementById('memory-value'),
    memoryBar: document.getElementById('memory-bar'),
    memoryTotal: document.getElementById('memory-total'),
    memoryUsed: document.getElementById('memory-used'),
    memoryFree: document.getElementById('memory-free'),

    // Disk
    diskBar: document.getElementById('disk-bar'),
    diskValue: document.getElementById('disk-value'),
    diskTotal: document.getElementById('disk-total'),
    diskUsed: document.getElementById('disk-used'),
    diskFree: document.getElementById('disk-free'),

    // Update
    refreshBtn: document.getElementById('refresh-btn'),
    updateTime: document.getElementById('update-time')
};

// Utility functions
function formatBytes(bytes, decimals = 2) {
    if (bytes === 0) return '0 Bytes';

    const k = 1024;
    const dm = decimals < 0 ? 0 : decimals;
    const sizes = ['Bytes', 'KB', 'MB', 'GB', 'TB'];

    const i = Math.floor(Math.log(bytes) / Math.log(k));

    return parseFloat((bytes / Math.pow(k, i)).toFixed(dm)) + ' ' + sizes[i];
}

function updateBar(element, percentage) {
    element.style.width = `${percentage}%`;

    // Change color based on percentage
    if (percentage < 50) {
        element.style.backgroundColor = '#4CAF50'; // Green
    } else if (percentage < 80) {
        element.style.backgroundColor = '#FFC107'; // Yellow
    } else {
        element.style.backgroundColor = '#F44336'; // Red
    }
}

function updateLastUpdated() {
    const now = new Date();
    elements.updateTime.textContent = `Last update: ${now.toLocaleTimeString()}`;
}

// Main function to fetch data
async function fetchMetrics() {
    try {
        const response = await fetch(API_URL);

        if (!response.ok) {
            throw new Error(`HTTP Error: ${response.status}`);
        }

        const data = await response.json();
        updateDashboard(data);
        updateLastUpdated();
    } catch (error) {
        console.error('Error fetching metrics:', error);
        elements.updateTime.textContent = `Error: ${error.message}`;
    }
}

// Update dashboard with received data
function updateDashboard(data) {
    // Server information
    elements.hostname.textContent = data.hostname;
    elements.osType.textContent = data.os_type;
    elements.architecture.textContent = data.architecture;
    elements.cpuCores.textContent = data.cpu_cores;
    elements.respondingServer.textContent = window.location.hostname;

    // CPU
    const cpuUsage = data.cpu_usage[0] || 0;
    elements.cpuValue.textContent = `${cpuUsage.toFixed(1)}%`;
    updateBar(elements.cpuBar, cpuUsage);

    // Memory
    const memoryPercentage = data.memory_info.used_percent;
    elements.memoryValue.textContent = `${memoryPercentage.toFixed(1)}%`;
    elements.memoryTotal.textContent = formatBytes(data.memory_info.total);
    elements.memoryUsed.textContent = formatBytes(data.memory_info.used);
    elements.memoryFree.textContent = formatBytes(data.memory_info.free);
    updateBar(elements.memoryBar, memoryPercentage);

    // Disk
    const diskPercentage = data.disk_info.used_percent;
    elements.diskValue.textContent = `${diskPercentage.toFixed(1)}%`;
    elements.diskTotal.textContent = formatBytes(data.disk_info.total);
    elements.diskUsed.textContent = formatBytes(data.disk_info.used);
    elements.diskFree.textContent = formatBytes(data.disk_info.free);
    updateBar(elements.diskBar, diskPercentage);
}

// Events
elements.refreshBtn.addEventListener('click', fetchMetrics);

// Initialization
document.addEventListener('DOMContentLoaded', () => {
    // Get initial data
    fetchMetrics();

    // Set up automatic updates
    setInterval(fetchMetrics, REFRESH_INTERVAL);
});