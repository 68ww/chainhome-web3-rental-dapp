<template>
    <div class="tenant-container">
        <!-- 导航栏 -->
        <nav class="navbar">
            <div class="nav-container">
                <div class="logo">区块链房屋出租管理系统</div>
                <div class="nav-menu">
                    <div class="nav-item" :class="{ active: currentComponentName === 'Home' }" @click="switchComponent('Home', Home)">首页</div>
                    <div class="nav-item" :class="{ active: currentComponentName === 'LeaseManagement' }" @click="switchComponent('LeaseManagement', LeaseManagement)">租赁管理</div>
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
        </nav>

        <!-- 主内容区 -->
        <div class="main-content">
            <!-- 动态组件 -->
            <component :is="currentComponent"></component>
        </div>

        <!-- 页脚 -->
        <footer class="footer">
            <div class="footer-container">
                <div class="footer-section">
                    <h3>关于我们</h3>
                    <p>区块链房屋出租管理系统是一个基于区块链技术的房屋租赁平台，旨在为租客和房东提供安全、透明、高效的租赁服务。</p>
                </div>
                <div class="footer-section">
                    <h3>快速链接</h3>
                    <ul>
                        <li><a href="#" @click.prevent="currentComponent = 'Home'">首页</a></li>
                        <li><a href="#" @click.prevent="currentComponent = 'LeaseManagement'">租赁管理</a></li>
                    </ul>
                </div>
                <div class="footer-section">
                    <h3>联系我们</h3>
                    <p>电话：400-123-4567</p>
                    <p>邮箱：contact@blockchain-rental.com</p>
                    <p>地址：北京市朝阳区区块链大厦</p>
                </div>
                <div class="footer-section">
                    <h3>关注我们</h3>
                    <p>微信公众号：区块链房屋租赁</p>
                    <p>微博：@区块链房屋租赁</p>
                </div>
            </div>
            <div class="footer-bottom">
                <p>&copy; 2026 区块链房屋出租管理系统 版权所有</p>
            </div>
        </footer>
    </div>
</template>
<script setup>
import { ref, onMounted, onUnmounted, provide } from 'vue'; 
// 导入子组件
import Home from '../components/tenant/Home.vue';
import LeaseManagement from '../components/tenant/LeaseManagement.vue';
import PersonalCenter from '../components/tenant/PersonalCenter.vue';

// 用户信息
const username = ref('租客');
const avatarText = ref('租');
const userId = ref(0);
const menuVisible = ref(false);
// 当前组件
const currentComponent = ref(Home);
const currentComponentName = ref('Home');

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
            userId.value = user.id || 0;
            // 取用户名的第一个字作为头像文本
            if (user.username) {
                avatarText.value = user.username.charAt(0);
            }
        } catch (error) {
            console.error('解析用户信息失败:', error);
        }
    }
    
    // 从localStorage获取保存的当前组件
    const savedComponent = localStorage.getItem('tenantCurrentComponent');
    if (savedComponent) {
        // 根据保存的组件名称设置当前组件
        switch (savedComponent) {
            case 'Home':
                currentComponent.value = Home;
                currentComponentName.value = 'Home';
                break;
            case 'LeaseManagement':
                currentComponent.value = LeaseManagement;
                currentComponentName.value = 'LeaseManagement';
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
    localStorage.setItem('tenantCurrentComponent', name);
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

// 提供Web3状态和用户信息给子组件
provide('web3', web3);
provide('web3Connected', web3Connected);
provide('currentAccount', currentAccount);
provide('accounts', accounts);
provide('userId', userId);
</script>
<style>
* {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
}

.tenant-container {
    font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
    background: #f5f7fa;
    color: #333;
}

/* 导航栏 */
.navbar {
    background: #ffffff;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
    padding: 15px 30px;
    position: sticky;
    top: 0;
    z-index: 1000;
}

.nav-container {
    display: flex;
    justify-content: space-between;
    align-items: center;
    max-width: 1200px;
    margin: 0 auto;
}

.logo {
    font-size: 20px;
    font-weight: 600;
    color: #4facfe;
}

.nav-menu {
    display: flex;
    gap: 20px;
    align-items: center;
}

.wallet-connect {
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

.nav-item {
    cursor: pointer;
    font-size: 14px;
    font-weight: 500;
    transition: color 0.3s ease;
}

.nav-item:hover {
    color: #4facfe;
}

.user-info {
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
    background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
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
    color: #4facfe;
}

/* 搜索栏 */
.search-section {
    background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
    padding: 60px 30px;
    text-align: center;
}

.search-container {
    max-width: 800px;
    margin: 0 auto;
}

.search-section h1 {
    font-size: 32px;
    font-weight: 600;
    color: white;
    margin-bottom: 10px;
}

.search-section p {
    font-size: 16px;
    color: white;
    margin-bottom: 30px;
    opacity: 0.9;
}

.search-form {
    display: flex;
    background: white;
    border-radius: 10px;
    padding: 10px;
    box-shadow: 0 5px 20px rgba(0, 0, 0, 0.1);
}

.search-form input {
    flex: 1;
    padding: 15px;
    border: none;
    outline: none;
    font-size: 14px;
}

.search-form select {
    padding: 15px;
    border: none;
    outline: none;
    font-size: 14px;
    border-left: 1px solid #e0e0e0;
}

.search-form button {
    padding: 0 30px;
    background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
    border: none;
    border-radius: 6px;
    color: white;
    font-weight: 500;
    cursor: pointer;
    transition: all 0.3s ease;
}

.search-form button:hover {
    transform: translateY(-2px);
    box-shadow: 0 5px 15px rgba(79, 172, 254, 0.3);
}

.nav-item.active {
    color: #4facfe;
    font-weight: 600;
}

/* 主内容区 */
.main-content {
    flex: 1;
    padding: 30px;
}

/* 页脚 */
.footer {
    background: #333;
    color: white;
    padding: 50px 30px;
    margin-top: 50px;
}

.footer-container {
    max-width: 1200px;
    margin: 0 auto;
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
    gap: 30px;
}

.footer-section h3 {
    font-size: 16px;
    font-weight: 600;
    margin-bottom: 20px;
}

.footer-section p {
    font-size: 14px;
    line-height: 1.5;
    margin-bottom: 10px;
    opacity: 0.8;
}

.footer-section ul {
    list-style: none;
}

.footer-section ul li {
    margin-bottom: 10px;
}

.footer-section ul li a {
    color: white;
    text-decoration: none;
    font-size: 14px;
    opacity: 0.8;
    transition: opacity 0.3s ease;
}

.footer-section ul li a:hover {
    opacity: 1;
}

.footer-bottom {
    text-align: center;
    padding-top: 30px;
    margin-top: 30px;
    border-top: 1px solid rgba(255, 255, 255, 0.1);
    font-size: 14px;
    opacity: 0.6;
}
</style>