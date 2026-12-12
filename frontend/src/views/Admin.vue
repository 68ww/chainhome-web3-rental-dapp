<template>
    <div class="admin-container">
        <!-- 顶部横条 -->
        <div class="top-bar">
            <div class="top-bar-left">
                <div class="logo">
                    <h1>区块链房屋出租管理系统</h1>
                </div>
            </div>
            <div class="top-bar-right">
                <!-- 钱包连接状态 -->
                <div class="wallet-connect" @click="toggleWalletMenu">
                    <span class="wallet-status" :class="{ connected: web3Connected }">
                        {{ web3Connected ? '已连接: ' + shortAddress(currentAccount) : '未连接' }}
                    </span>
                    <div class="wallet-menu" v-if="walletMenuVisible">
                        <div class="menu-item" v-if="accounts.length > 1" @click.stop="toggleAccountMenu">切换账户</div>
                        <div class="account-menu" v-if="accountMenuVisible">
                            <div 
                                v-for="(account, index) in accounts" 
                                :key="index"
                                class="account-item"
                                :class="{ active: account === currentAccount }"
                                @click.stop="switchAccount(account)"
                            >
                                {{ shortAddress(account) }}
                            </div>
                        </div>
                    </div>
                </div>
                <div class="user-info" @click="toggleMenu" style="cursor: pointer;">
                    <span>{{ username }}</span>
                    <div class="user-avatar">{{ avatarText }}</div>
                    <div class="user-menu" v-if="menuVisible">
                        <div class="user-menu-item" @click.stop="switchComponent('PersonalCenter', PersonalCenter)">个人中心</div>
                        <div class="user-menu-item" @click.stop="handleLogout">退出登录</div>
                    </div>
                </div>
            </div>
        </div>
        
        <div class="container">
            <!-- 侧边栏 -->
            <div class="sidebar">
                <div class="sidebar-menu">
                    <div class="menu-item" :class="{ active: currentComponentName === 'Dashboard' }" @click="switchComponent('Dashboard', Dashboard)">仪表盘</div>
                    <div class="menu-item" :class="{ active: currentComponentName === 'UserManagement' }" @click="switchComponent('UserManagement', UserManagement)">用户管理</div>
                    <div class="menu-item" :class="{ active: currentComponentName === 'PropertyManagement' }" @click="switchComponent('PropertyManagement', PropertyManagement)">房源管理</div>
                    <div class="menu-item" :class="{ active: currentComponentName === 'TransactionManagement' }" @click="switchComponent('TransactionManagement', TransactionManagement)">交易管理</div>
                </div>
            </div>

            <!-- 主内容区 -->
            <div class="main-content">
                <!-- 动态组件 -->
                <component :is="currentComponent"></component>
            </div>
        </div>
    </div>
</template>
<script setup>
import { ref, onMounted, onUnmounted, provide } from 'vue'; 
// 导入子组件
import Dashboard from '../components/admin/Dashboard.vue';
import UserManagement from '../components/admin/UserManagement.vue';
import PropertyManagement from '../components/admin/PropertyManagement.vue';
import TransactionManagement from '../components/admin/TransactionManagement.vue';
import PersonalCenter from '../components/admin/PersonalCenter.vue';

// 用户信息
const username = ref('管理员');
const avatarText = ref('管');
const menuVisible = ref(false);
// 当前组件
const currentComponent = ref(Dashboard);
const currentComponentName = ref('Dashboard');

// Web3相关状态
const web3 = ref(null);
const web3Connected = ref(false);
const accounts = ref([]);
const currentAccount = ref('');
const walletMenuVisible = ref(false);
const accountMenuVisible = ref(false);

// 组件挂载时执行
onMounted(() => {
    // 从localStorage获取用户信息
    const userInfo = localStorage.getItem('userInfo');
    if (userInfo) {
        try {
            const user = JSON.parse(userInfo);
            username.value = user.username;
            // 取用户名的第一个字作为头像文本
            if (user.username) {
                avatarText.value = user.username.charAt(0);
            }
        } catch (error) {
            console.error('解析用户信息失败:', error);
        }
    }
    
    // 从localStorage获取保存的当前组件
    const savedComponent = localStorage.getItem('adminCurrentComponent');
    if (savedComponent) {
        // 根据保存的组件名称设置当前组件
        switch (savedComponent) {
            case 'Dashboard':
                currentComponent.value = Dashboard;
                currentComponentName.value = 'Dashboard';
                break;
            case 'UserManagement':
                currentComponent.value = UserManagement;
                currentComponentName.value = 'UserManagement';
                break;
            case 'PropertyManagement':
                currentComponent.value = PropertyManagement;
                currentComponentName.value = 'PropertyManagement';
                break;
            case 'TransactionManagement':
                currentComponent.value = TransactionManagement;
                currentComponentName.value = 'TransactionManagement';
                break;

            case 'PersonalCenter':
                currentComponent.value = PersonalCenter;
                currentComponentName.value = 'PersonalCenter';
                break;
        }
    }
    
    // 自动连接Ganache
    connectToGanache();
    
    // 添加点击事件监听器
    document.addEventListener('click', handleClickOutside);
});

// 组件卸载时移除点击事件监听器
onUnmounted(() => {
    document.removeEventListener('click', handleClickOutside);
});

// 自动连接到Ganache
const connectToGanache = async () => {
    try {
        // 直接连接到Ganache，使用全局Web3
        web3.value = new window.Web3('http://127.0.0.1:7545');
        
        // 获取账户列表
        const accountsList = await web3.value.eth.getAccounts();
        if (accountsList.length > 0) {
            accounts.value = accountsList;
            currentAccount.value = accountsList[0];
            web3Connected.value = true;
            console.log('成功连接到Ganache:', currentAccount.value);
        } else {
            console.log('Ganache中没有可用账户');
        }
    } catch (error) {
        console.error('连接Ganache失败:', error);
    }
};

// 连接钱包
const connectWallet = async () => {
    try {
        if (typeof window.ethereum !== 'undefined') {
            // 请求用户授权
            const accountsList = await window.ethereum.request({ method: 'eth_requestAccounts' });
            accounts.value = accountsList;
            currentAccount.value = accountsList[0];
            // 使用window.ethereum作为提供商
            web3.value = new window.Web3(window.ethereum);
            web3Connected.value = true;
            console.log('钱包连接成功:', currentAccount.value);
        } else {
            console.log('Web3不可用');
        }
    } catch (error) {
        console.error('连接钱包失败:', error);
    }
};

// 断开连接
const disconnectWallet = () => {
    web3Connected.value = false;
    currentAccount.value = '';
    accounts.value = [];
    console.log('钱包已断开连接');
};

// 切换账户
const switchAccount = (account) => {
    currentAccount.value = account;
    accountMenuVisible.value = false;
    console.log('已切换到账户:', account);
};

// 切换钱包菜单显示状态
const toggleWalletMenu = () => {
    walletMenuVisible.value = !walletMenuVisible.value;
    if (walletMenuVisible.value) {
        menuVisible.value = false;
    }
};

// 切换组件
const switchComponent = (name, component) => {
    currentComponentName.value = name;
    currentComponent.value = component;
    // 保存当前组件到localStorage
    localStorage.setItem('adminCurrentComponent', name);
    // 切换组件后关闭菜单
    menuVisible.value = false;
};

// 切换菜单显示状态
const toggleMenu = () => {
    menuVisible.value = !menuVisible.value;
    if (menuVisible.value) {
        walletMenuVisible.value = false;
    }
};

// 切换账户菜单显示状态
const toggleAccountMenu = () => {
    accountMenuVisible.value = !accountMenuVisible.value;
};

// 点击外部关闭菜单
const handleClickOutside = (event) => {
    const userInfo = document.querySelector('.user-info');
    const walletConnect = document.querySelector('.wallet-connect');
    
    if (userInfo && !userInfo.contains(event.target)) {
        menuVisible.value = false;
    }
    
    if (walletConnect && !walletConnect.contains(event.target)) {
        walletMenuVisible.value = false;
        accountMenuVisible.value = false;
    }
};

// 缩短地址显示
const shortAddress = (address) => {
    if (!address) return '';
    return address.substring(0, 6) + '...' + address.substring(address.length - 4);
};

// 退出登录
const handleLogout = () => {
    // 清除localStorage中的用户信息
    localStorage.removeItem('userInfo');
    // 跳转到登录页面
    window.location.href = '/';
};

// 提供Web3状态给子组件
provide('web3', web3);
provide('web3Connected', web3Connected);
provide('currentAccount', currentAccount);
provide('accounts', accounts);
</script>
<style>
* {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
}

.admin-container {
    font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
    background: #f5f7fa;
    color: #333;
    min-height: 100vh;
}

/* 顶部横条 */
.top-bar {
    background: #ffffff;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
    padding: 0 30px;
    height: 60px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    z-index: 1000;
}

.top-bar-left .logo h1 {
    font-size: 18px;
    font-weight: 600;
    color: #3a86ff;
    margin: 0;
}

.top-bar-right {
    display: flex;
    align-items: center;
    gap: 20px;
}

.wallet-connect {
    display: flex;
    align-items: center;
    position: relative;
    cursor: pointer;
}

.wallet-status {
    padding: 8px 16px;
    border-radius: 20px;
    font-size: 14px;
    font-weight: 500;
    background: #f5f7fa;
    border: 1px solid #e0e0e0;
    transition: all 0.3s ease;
}

.wallet-status:hover {
    background: #e6f3ff;
    border-color: #4facfe;
}

.wallet-status.connected {
    background: #e6f3ff;
    border-color: #4facfe;
    color: #4facfe;
}

.wallet-menu {
    position: absolute;
    top: 100%;
    right: 0;
    margin-top: 5px;
    background: white;
    border-radius: 8px;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
    min-width: 200px;
    z-index: 1000;
    transition: all 0.3s ease;
}

.account-menu {
    background: #f9fafb;
    margin: 5px 0;
    padding: 5px 0;
    border-radius: 6px;
}

.account-item {
    padding: 10px 15px;
    font-size: 14px;
    cursor: pointer;
    transition: all 0.3s ease;
}

.account-item:hover {
    background: #e6f3ff;
    color: #4facfe;
}

.account-item.active {
    background: #4facfe;
    color: white;
}

.top-bar-right .user-info {
    display: flex;
    align-items: center;
    gap: 15px;
    position: relative;
    cursor: pointer;
}

.user-avatar {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    background: linear-gradient(135deg, #3a86ff 0%, #00b4d8 100%);
    display: flex;
    align-items: center;
    justify-content: center;
    color: white;
    font-weight: 600;
}

.user-menu {
    position: absolute;
    top: 100%;
    right: 0;
    margin-top: 5px;
    background: white;
    border-radius: 8px;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
    min-width: 120px;
    z-index: 1000;
    transition: all 0.3s ease;
}

.user-menu .user-menu-item {
    padding: 10px 15px;
    cursor: pointer;
    transition: all 0.3s ease;
    font-size: 14px;
}

.user-menu .user-menu-item:hover {
    background: #f5f7fa;
    color: #3a86ff;
}

.container {
    display: flex;
    min-height: 100vh;
    margin-top: 60px;
}

/* 侧边栏 */
.sidebar {
    width: 250px;
    background: #ffffff;
    box-shadow: 0 0 20px rgba(0, 0, 0, 0.1);
    padding: 30px 0;
    position: fixed;
    height: calc(100vh - 60px);
    overflow-y: auto;
    top: 60px;
    left: 0;
}

.sidebar-menu {
    margin-top: 10px;
}

.menu-item {
    padding: 15px 30px;
    cursor: pointer;
    transition: all 0.3s ease;
    border-left: 3px solid transparent;
    font-size: 14px;
    font-weight: 500;
}

.menu-item:hover {
    background: #f0f8ff;
    border-left-color: #3a86ff;
    color: #3a86ff;
}

.menu-item.active {
    background: #e6f3ff;
    border-left-color: #3a86ff;
    color: #3a86ff;
    font-weight: 600;
}

/* 主内容区 */
.main-content {
    flex: 1;
    padding: 30px;
    margin-left: 250px; /* 与sidebar宽度一致 */
    min-height: calc(100vh - 60px); /* 减去顶部栏高度 */
}

/* 页面标题 */
.page-header {
    margin-bottom: 30px;
}

.page-header h1 {
    font-size: 24px;
    font-weight: 600;
    color: #333;
    margin: 0;
}

/* 统计卡片 */
.stats-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
    gap: 20px;
    margin-bottom: 30px;
}

.stat-card {
    background: #ffffff;
    padding: 25px;
    border-radius: 10px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
    transition: all 0.3s ease;
}

.stat-card:hover {
    transform: translateY(-5px);
    box-shadow: 0 5px 20px rgba(0, 0, 0, 0.15);
}

.stat-card .icon {
    width: 50px;
    height: 50px;
    border-radius: 10px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 20px;
    margin-bottom: 15px;
}

.stat-card .icon.users {
    background: rgba(79, 172, 254, 0.1);
    color: #4facfe;
}

.stat-card .icon.properties {
    background: rgba(102, 191, 171, 0.1);
    color: #66bfab;
}

.stat-card .icon.transactions {
    background: rgba(255, 159, 64, 0.1);
    color: #ff9f40;
}

.stat-card .icon.contracts {
    background: rgba(255, 99, 132, 0.1);
    color: #ff6384;
}

.stat-card h3 {
    font-size: 14px;
    font-weight: 500;
    color: #666;
    margin-bottom: 10px;
}

.stat-card .value {
    font-size: 24px;
    font-weight: 600;
    color: #333;
}

.stat-card .change {
    font-size: 12px;
    margin-top: 5px;
}

.stat-card .change.positive {
    color: #27ae60;
}

.stat-card .change.negative {
    color: #e74c3c;
}

/* 数据图表区域 */
.charts-section {
    display: grid;
    grid-template-columns: 2fr 1fr;
    gap: 20px;
    margin-bottom: 30px;
}

.chart-card {
    background: #ffffff;
    padding: 25px;
    border-radius: 10px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
}

.chart-card h3 {
    font-size: 16px;
    font-weight: 600;
    margin-bottom: 20px;
    color: #333;
}

.chart-placeholder {
    height: 250px;
    background: #f5f7fa;
    border-radius: 8px;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #999;
}

/* 最近活动 */
.activity-section {
    background: #ffffff;
    padding: 25px;
    border-radius: 10px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
}

.activity-section h3 {
    font-size: 16px;
    font-weight: 600;
    margin-bottom: 20px;
    color: #333;
}

.activity-list {
    list-style: none;
}

.activity-item {
    padding: 15px 0;
    border-bottom: 1px solid #e0e0e0;
    display: flex;
    align-items: flex-start;
    gap: 15px;
}

.activity-item:last-child {
    border-bottom: none;
}

.activity-icon {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
}

.activity-icon.user {
    background: rgba(79, 172, 254, 0.1);
    color: #4facfe;
}

.activity-icon.property {
    background: rgba(102, 191, 171, 0.1);
    color: #66bfab;
}

.activity-icon.transaction {
    background: rgba(255, 159, 64, 0.1);
    color: #ff9f40;
}

.activity-content {
    flex: 1;
}

.activity-content p {
    font-size: 14px;
    margin-bottom: 5px;
}

.activity-time {
    font-size: 12px;
    color: #999;
}
</style>