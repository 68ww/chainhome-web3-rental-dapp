<template>
    <div>
        <!-- 页面标题 -->
        <div class="page-header">
            <h1>房源管理</h1>
        </div>

        <!-- 房源管理内容 -->
        <div class="property-management">
            <div class="search-box">
                <input type="text" v-model="searchKeyword" placeholder="搜索房源...">
                <select v-model="selectedStatus" @change="handleSearch">
                    <option value="all">所有状态</option>
                    <option value="rented">已出租</option>
                    <option value="published">空置</option>
                    <option value="pending">待审核</option>
                    <option value="rejected">未通过</option>
                </select>
                <select v-model="selectedArea" @change="handleSearch">
                    <option value="all">所有区域</option>
                    <option value="center">市中心</option>
                    <option value="suburb">郊区</option>
                    <option value="business">商圈</option>
                </select>
                <button class="btn btn-primary" @click="handleSearch">搜索</button>
            </div>

            <!-- 加载状态 -->
            <div v-if="loadingProperties" class="loading-state">
                <div class="loading-spinner"></div>
                <p>加载中...</p>
            </div>
            
            <!-- 无房源状态 -->
            <div v-else-if="!properties || properties.length === 0" class="empty-state">
                <div class="empty-icon">🏠</div>
                <h3>暂无房源</h3>
                <p>当前没有房源信息</p>
            </div>
            
            <!-- 房源列表 -->
            <div v-else-if="filteredProperties.length > 0" class="property-grid">
                <div v-for="property in getCurrentPageItems()" :key="property.id" class="property-card">
                    <div class="property-image">
                        <img 
                            v-if="property.images && parseImages(property.images).length > 0" 
                            :src="parseImages(property.images)[0]" 
                            :alt="property.title"
                        >
                        <span v-else>🏠</span>
                    </div>
                    <div class="property-info">
                        <h3>{{ property.title }}</h3>
                        <div class="property-details">
                            <span>{{ property.house_type }}</span>
                            <span>{{ property.area_size }}㎡</span>
                            <span>{{ getDirectionText(property.direction) }}</span>
                        </div>
                        <div class="property-price">¥{{ property.rent.toLocaleString() }}/月</div>
                        <div class="property-tags">
                            <span v-if="property.air_conditioner" class="tag">空调</span>
                            <span v-if="property.refrigerator" class="tag">冰箱</span>
                            <span v-if="property.washer" class="tag">洗衣机</span>
                            <span v-if="property.tv" class="tag">电视</span>
                            <span v-if="property.wifi" class="tag">网络</span>
                        </div>
                        <div class="property-landlord">
                            房东: {{ property.landlordUsername || property.landlord_username || '未知' }}
                        </div>
                        <div :class="['property-status', {
                            'status-rented': property.status === 'rented',
                            'status-vacant': property.status === 'published',
                            'status-pending': property.status === 'pending',
                            'status-rejected': property.status === 'rejected'
                        }]">
                            {{ property.status === 'rented' ? '已出租' : property.status === 'published' ? '空置' : property.status === 'pending' ? '待审核' : '未通过' }}
                        </div>
                        <div class="property-actions">
                            <!-- 待审核状态的房源显示批准、拒绝和查看详情按钮 -->
                            <template v-if="property.status === 'pending'">
                                <button class="btn btn-sm btn-success" @click="approveProperty(property)" :disabled="isLoading">
                                    <span v-if="isLoading">处理中...</span>
                                    <span v-else>批准</span>
                                </button>
                                <button class="btn btn-sm btn-danger" @click="rejectProperty(property)" :disabled="isLoading">
                                    <span v-if="isLoading">处理中...</span>
                                    <span v-else>拒绝</span>
                                </button>
                                <button class="btn btn-sm btn-primary" @click="viewPropertyDetail(property)" :disabled="isLoading">查看详情</button>
                            </template>
                            <!-- 其他状态的房源显示编辑和删除按钮 -->
                            <template v-else>
                                <button class="btn btn-sm btn-primary" @click="editProperty(property)">编辑</button>
                                <button v-if="property.status !== 'rented'" class="btn btn-sm btn-danger" @click="confirmDeleteProperty(property)">删除</button>
                                <button class="btn btn-sm btn-info" @click="viewPropertyDetail(property)">查看详情</button>
                            </template>
                        </div>
                    </div>
                </div>
            </div>

            <!-- 分页控件 -->
            <div v-if="filteredProperties.length > 0" class="pagination">
                <button class="btn btn-sm" @click="changePage(1)" :disabled="currentPage === 1">首页</button>
                <button class="btn btn-sm" @click="changePage(currentPage - 1)" :disabled="currentPage === 1">上一页</button>
                <span class="page-info">
                    第 {{ currentPage }} / {{ totalPages }} 页
                </span>
                <button class="btn btn-sm" @click="changePage(currentPage + 1)" :disabled="currentPage === totalPages">下一页</button>
                <button class="btn btn-sm" @click="changePage(totalPages)" :disabled="currentPage === totalPages">末页</button>
            </div>
        </div>

        <!-- 房源详情模态框 -->
        <div class="modal-overlay" v-if="showDetailModal" @click="closeDetailModal">
            <div class="modal-content modal-content-large" @click.stop>
                <div class="modal-header">
                    <h2>房源详情</h2>
                    <button class="close-btn" @click="closeDetailModal">&times;</button>
                </div>
                <div class="modal-body" v-if="selectedProperty">
                    <!-- 图片轮播 -->
                    <div class="property-detail-images">
                        <div class="image-carousel">
                            <div class="carousel-container">
                                <div v-if="parseImages(selectedProperty.images).length > 1" class="carousel-controls">
                                    <button class="carousel-btn prev" @click="prevImage">&lt;</button>
                                    <button class="carousel-btn next" @click="nextImage">&gt;</button>
                                </div>
                                <img 
                                    v-if="parseImages(selectedProperty.images).length > 0" 
                                    :src="parseImages(selectedProperty.images)[currentImageIndex]" 
                                    :alt="selectedProperty.title + ' 图片 ' + (currentImageIndex + 1)"
                                    class="carousel-image"
                                >
                                <div v-else class="no-image">
                                    <span>🏠</span>
                                    <p>暂无图片</p>
                                </div>
                                <div v-if="parseImages(selectedProperty.images).length > 1" class="carousel-indicators">
                                    <span 
                                        v-for="(image, index) in parseImages(selectedProperty.images)" 
                                        :key="index" 
                                        :class="{ active: index === currentImageIndex }"
                                        @click="currentImageIndex = index"
                                    ></span>
                                </div>
                            </div>
                        </div>
                    </div>

                    <!-- 基本信息 -->
                    <div class="property-detail-section">
                        <h3>基本信息</h3>
                        <div class="detail-grid">
                            <div class="detail-item">
                                <label>房源标题</label>
                                <span>{{ selectedProperty.title }}</span>
                            </div>
                            <div class="detail-item">
                                <label>所在区域</label>
                                <span>{{ selectedProperty.area === 'center' ? '市中心' : selectedProperty.area === 'suburb' ? '郊区' : selectedProperty.area === 'business' ? '商圈' : selectedProperty.area }}</span>
                            </div>
                            <div class="detail-item">
                                <label>详细地址</label>
                                <span>{{ selectedProperty.address }}</span>
                            </div>
                            <div class="detail-item">
                                <label>详细描述</label>
                                <span>{{ selectedProperty.description }}</span>
                            </div>
                        </div>
                    </div>

                    <!-- 房屋属性 -->
                    <div class="property-detail-section">
                        <h3>房屋属性</h3>
                        <div class="detail-grid">
                            <div class="detail-item">
                                <label>户型</label>
                                <span>{{ selectedProperty.house_type }}</span>
                            </div>
                            <div class="detail-item">
                                <label>建筑面积</label>
                                <span>{{ selectedProperty.area_size }}㎡</span>
                            </div>
                            <div class="detail-item">
                                <label>朝向</label>
                                <span>{{ getDirectionText(selectedProperty.direction) }}</span>
                            </div>
                            <div class="detail-item">
                                <label>装修情况</label>
                                <span>{{ getDecorationText(selectedProperty.decoration) }}</span>
                            </div>
                        </div>
                    </div>

                    <!-- 租赁信息 -->
                    <div class="property-detail-section">
                        <h3>租赁信息</h3>
                        <div class="detail-grid">
                            <div class="detail-item">
                                <label>租金</label>
                                <span>¥{{ selectedProperty.rent.toLocaleString() }}/月</span>
                            </div>
                            <div class="detail-item">
                                <label>押金</label>
                                <span>¥{{ selectedProperty.deposit.toLocaleString() }}</span>
                            </div>

                            <div class="detail-item">
                                <label>房源状态</label>
                                <span :class="{
                                    'status-badge-pending': selectedProperty.status === 'pending',
                                    'status-badge-published': selectedProperty.status === 'published',
                                    'status-badge-rented': selectedProperty.status === 'rented',
                                    'status-badge-rejected': selectedProperty.status === 'rejected'
                                }">
                                    {{ selectedProperty.status === 'pending' ? '待审核' : selectedProperty.status === 'published' ? '已发布' : selectedProperty.status === 'rented' ? '已出租' : '未通过' }}
                                </span>
                            </div>
                        </div>
                    </div>

                    <!-- 配套设施 -->
                    <div class="property-detail-section">
                        <h3>配套设施</h3>
                        <div class="facility-list">
                            <span v-if="selectedProperty.air_conditioner" class="facility-badge">空调</span>
                            <span v-if="selectedProperty.refrigerator" class="facility-badge">冰箱</span>
                            <span v-if="selectedProperty.washer" class="facility-badge">洗衣机</span>
                            <span v-if="selectedProperty.tv" class="facility-badge">电视</span>
                            <span v-if="selectedProperty.wifi" class="facility-badge">网络</span>
                            <span v-if="selectedProperty.parking" class="facility-badge">停车位</span>
                            <span v-if="selectedProperty.gas" class="facility-badge">天然气</span>
                            <span v-if="selectedProperty.water_heater" class="facility-badge">热水器</span>
                            <span v-if="!selectedProperty.air_conditioner && !selectedProperty.refrigerator && !selectedProperty.washer && !selectedProperty.tv && !selectedProperty.wifi && !selectedProperty.parking && !selectedProperty.gas && !selectedProperty.water_heater" class="no-facilities">
                                暂无配套设施
                            </span>
                        </div>
                    </div>

                    <!-- 房东信息 -->
                    <div class="property-detail-section">
                        <h3>房东信息</h3>
                        <div class="detail-grid">
                            <div class="detail-item">
                                <label>房东姓名</label>
                                <span>{{ selectedProperty.landlordUsername || selectedProperty.landlord_username || '未知' }}</span>
                            </div>
                            <div class="detail-item">
                                <label>电话号码</label>
                                <span>{{ selectedProperty.landlord_phone || '未知' }}</span>
                            </div>
                            <div class="detail-item">
                                <label>区块链地址</label>
                                <span class="hash-value">{{ selectedProperty.blockchain_address }}</span>
                            </div>
                        </div>
                    </div>

                    <!-- 区块链信息 -->
                    <div class="property-detail-section">
                        <h3>区块链信息</h3>
                        <div class="detail-grid">
                            <div class="detail-item">
                                <label>数据哈希</label>
                                <span class="hash-value">{{ selectedProperty.data_hash }}</span>
                            </div>
                            <div class="detail-item">
                                <label>交易哈希</label>
                                <span class="hash-value">{{ selectedProperty.transaction_hash || '未上链' }}</span>
                            </div>
                        </div>
                    </div>
                </div>
                <div class="modal-footer">
                    <button class="btn btn-primary" @click="closeDetailModal">关闭</button>
                </div>
            </div>
        </div>

        <!-- 编辑房源模态框 -->
        <div class="modal-overlay" v-if="showEditModal" @click="closeEditModal">
            <div class="modal-content modal-content-large" @click.stop>
                <div class="modal-header">
                    <h2>编辑房源</h2>
                    <button class="close-btn" @click="closeEditModal">&times;</button>
                </div>
                <div class="modal-body">
                    <form @submit.prevent="submitEditProperty">
                        <!-- 基本信息 -->
                        <div class="form-section">
                            <h3>基本信息</h3>
                            <div class="form-row">
                                <div class="form-group">
                                    <label for="edit-property-title">房源标题</label>
                                    <input type="text" id="edit-property-title" v-model="editFormData.title" placeholder="请输入房源标题">
                                </div>
                                <div class="form-group">
                                    <label for="edit-property-area">所在区域</label>
                                    <select id="edit-property-area" v-model="editFormData.area">
                                        <option value="">请选择所在区域</option>
                                        <option value="center">市中心</option>
                                        <option value="suburb">郊区</option>
                                        <option value="business">商圈</option>
                                    </select>
                                </div>
                            </div>
                            <div class="form-row">
                                <div class="form-group">
                                    <label for="edit-property-address">详细地址</label>
                                    <input type="text" id="edit-property-address" v-model="editFormData.address" placeholder="请输入详细地址">
                                </div>
                            </div>
                            <div class="form-row">
                                <div class="form-group">
                                    <label for="edit-property-description">详细描述</label>
                                    <textarea id="edit-property-description" v-model="editFormData.description" placeholder="请输入详细描述" rows="3"></textarea>
                                </div>
                            </div>
                        </div>

                        <!-- 房屋属性 -->
                        <div class="form-section">
                            <h3>房屋属性</h3>
                            <div class="form-row">
                                <div class="form-group">
                                    <label for="edit-property-house-type">户型</label>
                                    <select id="edit-property-house-type" v-model="editFormData.houseType">
                                        <option value="">请选择户型</option>
                                        <option value="1室0厅">1室0厅</option>
                                        <option value="1室1厅">1室1厅</option>
                                        <option value="2室1厅">2室1厅</option>
                                        <option value="2室2厅">2室2厅</option>
                                        <option value="3室2厅">3室2厅</option>
                                    </select>
                                </div>
                                <div class="form-group">
                                    <label for="edit-property-area-size">建筑面积</label>
                                    <input type="number" id="edit-property-area-size" v-model="editFormData.areaSize" placeholder="请输入建筑面积">
                                </div>
                            </div>
                            <div class="form-row">
                                <div class="form-group">
                                    <label for="edit-property-direction">朝向</label>
                                    <select id="edit-property-direction" v-model="editFormData.direction">
                                        <option value="">请选择朝向</option>
                                        <option value="east">东</option>
                                        <option value="south">南</option>
                                        <option value="west">西</option>
                                        <option value="north">北</option>
                                        <option value="northeast">东北</option>
                                        <option value="southeast">东南</option>
                                        <option value="northwest">西北</option>
                                        <option value="southwest">西南</option>
                                    </select>
                                </div>
                                <div class="form-group">
                                    <label for="edit-property-decoration">装修情况</label>
                                    <select id="edit-property-decoration" v-model="editFormData.decoration">
                                        <option value="">请选择装修情况</option>
                                        <option value="rough">毛坯</option>
                                        <option value="simple">简装</option>
                                        <option value="medium">中装</option>
                                        <option value="luxury">精装</option>
                                    </select>
                                </div>
                            </div>
                        </div>

                        <!-- 租赁信息 -->
                        <div class="form-section">
                            <h3>租赁信息</h3>
                            <div class="form-row">
                                <div class="form-group">
                                    <label for="edit-property-rent">租金</label>
                                    <input type="number" id="edit-property-rent" v-model="editFormData.rent" placeholder="请输入租金">
                                </div>
                                <div class="form-group">
                                    <label for="edit-property-deposit">押金</label>
                                    <input type="number" id="edit-property-deposit" v-model="editFormData.deposit" placeholder="请输入押金">
                                </div>

                            </div>
                        </div>

                        <!-- 配套设施 -->
                        <div class="form-section">
                            <h3>配套设施</h3>
                            <div class="facility-checkboxes">
                                <label>
                                    <input type="checkbox" v-model="editFormData.airConditioner"> 空调
                                </label>
                                <label>
                                    <input type="checkbox" v-model="editFormData.refrigerator"> 冰箱
                                </label>
                                <label>
                                    <input type="checkbox" v-model="editFormData.washer"> 洗衣机
                                </label>
                                <label>
                                    <input type="checkbox" v-model="editFormData.tv"> 电视
                                </label>
                                <label>
                                    <input type="checkbox" v-model="editFormData.wifi"> 网络
                                </label>
                                <label>
                                    <input type="checkbox" v-model="editFormData.parking"> 停车位
                                </label>
                                <label>
                                    <input type="checkbox" v-model="editFormData.gas"> 天然气
                                </label>
                                <label>
                                    <input type="checkbox" v-model="editFormData.waterHeater"> 热水器
                                </label>
                            </div>
                        </div>

                        <!-- 图片上传 -->
                        <div class="form-section">
                            <h3>图片上传</h3>
                            <div class="image-upload">
                                <div class="upload-area">
                                    <input type="file" id="edit-property-images" multiple accept="image/*" @change="handleEditImageUpload">
                                    <label for="edit-property-images">
                                        <span class="upload-icon">📷</span>
                                        <p>点击或拖拽上传图片</p>
                                        <p class="upload-hint">支持JPG、PNG格式，最多上传3张</p>
                                    </label>
                                </div>
                                <!-- 图片预览 -->
                                <div v-if="editPreviewImages.length > 0" class="image-preview">
                                    <h4>图片预览</h4>
                                    <div class="preview-grid">
                                        <div v-for="(image, index) in editPreviewImages" :key="index" class="preview-item">
                                            <img :src="image" :alt="'预览图 ' + (index + 1)" class="preview-image">
                                            <button class="remove-image" @click="removeEditImage(index)">×</button>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </div>
                    </form>
                </div>
                <div class="modal-footer">
                    <button class="btn btn-secondary" @click="closeEditModal">取消</button>
                    <button class="btn btn-primary" @click="submitEditProperty" :disabled="isEditLoading">
                        {{ isEditLoading ? '提交中...' : '提交' }}
                    </button>
                </div>
            </div>
        </div>

        <!-- 删除确认模态框 -->
        <div class="modal-overlay" v-if="showDeleteModal" @click="closeDeleteModal">
            <div class="modal-content" @click.stop>
                <div class="modal-header">
                    <h2>确认删除</h2>
                    <button class="close-btn" @click="closeDeleteModal">&times;</button>
                </div>
                <div class="modal-body">
                    <p>确定要删除房源 "{{ propertyToDelete?.title }}" 吗？此操作不可撤销。</p>
                </div>
                <div class="modal-footer">
                    <button class="btn btn-secondary" @click="closeDeleteModal">取消</button>
                    <button class="btn btn-danger" @click="deleteProperty" :disabled="isDeleteLoading">
                        {{ isDeleteLoading ? '删除中...' : '删除' }}
                    </button>
                </div>
            </div>
        </div>
    </div>
</template>

<script setup>
import { ref, onMounted, inject } from 'vue';

// 搜索关键词
const searchKeyword = ref('');
// 选中的状态
const selectedStatus = ref('all');
// 选中的区域
const selectedArea = ref('all');
// 房源列表
const properties = ref([]);
// 过滤后的房源列表
const filteredProperties = ref([]);
// 加载房源列表的状态
const loadingProperties = ref(false);

// 房源详情模态框
const showDetailModal = ref(false);
const selectedProperty = ref(null);
// 当前图片索引
const currentImageIndex = ref(0);

// 编辑房源相关
const showEditModal = ref(false);
const editingProperty = ref(null);
const editFormData = ref({
    title: '',
    area: '',
    address: '',
    description: '',
    houseType: '',
    areaSize: '',
    direction: '',
    decoration: '',
    rent: '',
    deposit: '',
    rentType: '',
    airConditioner: false,
    refrigerator: false,
    washer: false,
    tv: false,
    wifi: false,
    parking: false,
    gas: false,
    waterHeater: false,
    images: []
});
const editPreviewImages = ref([]);
const isEditLoading = ref(false);
const editErrorMessage = ref('');
const editSuccessMessage = ref('');

// 删除房源相关
const showDeleteModal = ref(false);
const propertyToDelete = ref(null);
const isDeleteLoading = ref(false);

// 从父组件注入web3相关数据
const web3 = inject('web3');
const web3Connected = inject('web3Connected');
const currentAccount = inject('currentAccount');

// 合约实例
let propertyContract = null;
let contractAddress = '';

// 查看房源详情
const viewPropertyDetail = (property) => {
    selectedProperty.value = property;
    currentImageIndex.value = 0; // 重置图片索引
    showDetailModal.value = true;
};

// 关闭详情模态框
const closeDetailModal = () => {
    showDetailModal.value = false;
    selectedProperty.value = null;
    currentImageIndex.value = 0; // 重置图片索引
};

// 切换到上一张图片
const prevImage = () => {
    if (selectedProperty.value) {
        const images = parseImages(selectedProperty.value.images);
        if (images.length > 1) {
            currentImageIndex.value = (currentImageIndex.value - 1 + images.length) % images.length;
        }
    }
};

// 切换到下一张图片
const nextImage = () => {
    if (selectedProperty.value) {
        const images = parseImages(selectedProperty.value.images);
        if (images.length > 1) {
            currentImageIndex.value = (currentImageIndex.value + 1) % images.length;
        }
    }
};

// 审核状态
const isLoading = ref(false);

// 提示信息
const showMessage = (message, type = 'success') => {
    // 创建提示元素
    const messageElement = document.createElement('div');
    messageElement.className = `message ${type}`;
    messageElement.textContent = message;
    messageElement.style.cssText = `
        position: fixed;
        top: 20px;
        right: 20px;
        padding: 12px 20px;
        border-radius: 4px;
        color: white;
        font-size: 14px;
        z-index: 9999;
        animation: slideIn 0.3s ease-out;
    `;
    
    // 根据类型设置颜色
    if (type === 'success') {
        messageElement.style.backgroundColor = '#4caf50';
    } else if (type === 'error') {
        messageElement.style.backgroundColor = '#f44336';
    } else if (type === 'warning') {
        messageElement.style.backgroundColor = '#ff9800';
    }
    
    // 添加动画样式
    const style = document.createElement('style');
    style.textContent = `
        @keyframes slideIn {
            from {
                transform: translateX(100%);
                opacity: 0;
            }
            to {
                transform: translateX(0);
                opacity: 1;
            }
        }
        .message {
            box-shadow: 0 2px 8px rgba(0, 0, 0, 0.15);
        }
    `;
    document.head.appendChild(style);
    
    // 添加到页面
    document.body.appendChild(messageElement);
    
    // 3秒后移除
    setTimeout(() => {
        messageElement.style.animation = 'slideIn 0.3s ease-out reverse';
        setTimeout(() => {
            document.body.removeChild(messageElement);
            document.head.removeChild(style);
        }, 300);
    }, 3000);
};





// 加载智能合约
const loadContract = async () => {
    if (!web3.value) return;
    
    try {
        // 从编译部署后的JSON文件中获取合约数据
        const response = await fetch('/contracts/PropertyContract.json');
        if (!response.ok) {
            throw new Error('获取合约文件失败');
        }
        const contractData = await response.json();
        
        // 提取ABI和合约地址
        const abi = contractData.abi;
        contractAddress = contractData.networks['5777'].address; // 5777是Ganache的网络ID
        
        // 创建合约实例
        propertyContract = new web3.value.eth.Contract(abi, contractAddress);
        console.log('智能合约加载成功，合约地址:', contractAddress);
    } catch (error) {
        console.error('加载智能合约失败:', error);
    }
};

// 批准房源
const approveProperty = async (property) => {
    isLoading.value = true;
    try {
        const response = await fetch('http://localhost:8080/api/properties/approve', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({
                id: property.id
            })
        });
        
        if (!response.ok) {
            throw new Error('批准房源失败');
        }
        
        const data = await response.json();
        if (data.code === 200) {
            console.log('批准房源成功');
            
            // 调用智能合约更新链上状态
            if (web3Connected.value && propertyContract) {
                try {
                    // 调用合约更新房源状态（1代表Published状态）
                    const tx = await propertyContract.methods.updatePropertyStatus(property.id, 1)
                        .send({ 
                            from: currentAccount.value,
                            gas: 3000000 // 增加gas限制
                        });
                    
                    console.log('智能合约状态更新成功:', tx.transactionHash);
                } catch (error) {
                    console.error('智能合约状态更新失败:', error);
                    // 上链失败不影响房源更新，只是记录错误
                }
            }
            
            showMessage('批准房源成功');
            // 重新获取房源列表
            await fetchProperties();
        } else {
            console.error('批准房源失败:', data.message);
            showMessage('批准房源失败: ' + data.message, 'error');
        }
    } catch (error) {
        console.error('批准房源失败:', error);
        showMessage('批准房源失败: ' + error.message, 'error');
    } finally {
        isLoading.value = false;
    }
};

// 拒绝房源
const rejectProperty = async (property) => {
    isLoading.value = true;
    try {
        const response = await fetch('http://localhost:8080/api/properties/reject', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({
                id: property.id
            })
        });
        
        if (!response.ok) {
            throw new Error('拒绝房源失败');
        }
        
        const data = await response.json();
        if (data.code === 200) {
            console.log('拒绝房源成功');
            
            // 调用智能合约更新链上状态
            if (web3Connected.value && propertyContract) {
                try {
                    // 调用合约更新房源状态（3代表Rejected状态）
                    const tx = await propertyContract.methods.updatePropertyStatus(property.id, 3)
                        .send({ 
                            from: currentAccount.value,
                            gas: 3000000 // 增加gas限制
                        });
                    
                    console.log('智能合约状态更新成功:', tx.transactionHash);
                } catch (error) {
                    console.error('智能合约状态更新失败:', error);
                    // 上链失败不影响房源更新，只是记录错误
                }
            }
            
            showMessage('拒绝房源成功');
            // 重新获取房源列表
            await fetchProperties();
        } else {
            console.error('拒绝房源失败:', data.message);
            showMessage('拒绝房源失败: ' + data.message, 'error');
        }
    } catch (error) {
        console.error('拒绝房源失败:', error);
        showMessage('拒绝房源失败: ' + error.message, 'error');
    } finally {
        isLoading.value = false;
    }
};

// 编辑房源
const editProperty = (property) => {
    editingProperty.value = property;
    // 填充表单数据
    editFormData.value = {
        title: property.title,
        area: property.area,
        address: property.address,
        description: property.description,
        houseType: property.house_type,
        areaSize: property.area_size.toString(),
        direction: property.direction,
        decoration: property.decoration,
        rent: property.rent.toString(),
        deposit: property.deposit.toString(),
        airConditioner: property.air_conditioner,
        refrigerator: property.refrigerator,
        washer: property.washer,
        tv: property.tv,
        wifi: property.wifi,
        parking: property.parking,
        gas: property.gas,
        waterHeater: property.water_heater,
        images: parseImages(property.images)
    };
    // 填充图片预览
    editPreviewImages.value = parseImages(property.images);
    // 打开编辑模态框
    showEditModal.value = true;
};

// 关闭编辑模态框
const closeEditModal = () => {
    showEditModal.value = false;
    editingProperty.value = null;
    // 重置表单
    resetEditForm();
};

// 重置编辑表单
const resetEditForm = () => {
    editFormData.value = {
        title: '',
        area: '',
        address: '',
        description: '',
        houseType: '',
        areaSize: '',
        direction: '',
        decoration: '',
        rent: '',
        deposit: '',
        airConditioner: false,
        refrigerator: false,
        washer: false,
        tv: false,
        wifi: false,
        parking: false,
        gas: false,
        waterHeater: false,
        images: []
    };
    editPreviewImages.value = [];
    editErrorMessage.value = '';
    editSuccessMessage.value = '';
};

// 处理编辑图片上传
const handleEditImageUpload = (event) => {
    const files = event.target.files;
    if (files.length > 0) {
        // 限制最多上传3张图片
        const remainingSlots = 3 - editFormData.value.images.length;
        if (remainingSlots <= 0) {
            console.error('最多只能上传3张图片');
            showMessage('最多只能上传3张图片', 'error');
            return;
        }
        
        // 计算实际可以上传的图片数量
        const uploadCount = Math.min(files.length, remainingSlots);
        
        for (let i = 0; i < uploadCount; i++) {
            const file = files[i];
            if (file.type.startsWith('image/')) {
                // 限制文件大小为2MB
                if (file.size > 2 * 1024 * 1024) {
                    console.error('文件大小超过2MB');
                    showMessage('文件大小超过2MB', 'error');
                    continue;
                }
                
                const reader = new FileReader();
                reader.onload = (e) => {
                    editFormData.value.images.push(e.target.result);
                    editPreviewImages.value.push(e.target.result);
                    console.log('图片转换为base64成功，共', editFormData.value.images.length, '张');
                };
                reader.readAsDataURL(file);
            }
        }
    }
};

// 移除编辑图片
const removeEditImage = (index) => {
    // 从预览列表中移除
    editPreviewImages.value.splice(index, 1);
    // 更新表单数据
    editFormData.value.images.splice(index, 1);
    console.log('图片已移除，剩余', editPreviewImages.value.length, '张');
};

// 验证编辑表单
const validateEditForm = () => {
    if (!editFormData.value.title) {
        editErrorMessage.value = '请输入房源标题';
        showMessage('请输入房源标题', 'error');
        return false;
    }
    if (!editFormData.value.area) {
        editErrorMessage.value = '请选择所在区域';
        showMessage('请选择所在区域', 'error');
        return false;
    }
    if (!editFormData.value.address) {
        editErrorMessage.value = '请输入详细地址';
        showMessage('请输入详细地址', 'error');
        return false;
    }
    if (!editFormData.value.houseType) {
        editErrorMessage.value = '请选择户型';
        showMessage('请选择户型', 'error');
        return false;
    }
    if (!editFormData.value.areaSize) {
        editErrorMessage.value = '请输入建筑面积';
        showMessage('请输入建筑面积', 'error');
        return false;
    }
    if (!editFormData.value.direction) {
        editErrorMessage.value = '请选择朝向';
        showMessage('请选择朝向', 'error');
        return false;
    }
    if (!editFormData.value.decoration) {
        editErrorMessage.value = '请选择装修情况';
        showMessage('请选择装修情况', 'error');
        return false;
    }
    if (!editFormData.value.rent) {
        editErrorMessage.value = '请输入租金';
        showMessage('请输入租金', 'error');
        return false;
    }
    if (!editFormData.value.deposit) {
        editErrorMessage.value = '请输入押金';
        showMessage('请输入押金', 'error');
        return false;
    }

    return true;
};

// 提交编辑房源
const submitEditProperty = async () => {
    // 验证表单
    if (!validateEditForm()) {
        return;
    }
    
    isEditLoading.value = true;
    editErrorMessage.value = '';
    
    try {
        // 准备请求数据
        const propertyData = {
            id: editingProperty.value.id,
            title: editFormData.value.title,
            area: editFormData.value.area,
            address: editFormData.value.address,
            description: editFormData.value.description,
            house_type: editFormData.value.houseType,
            area_size: parseFloat(editFormData.value.areaSize),
            direction: editFormData.value.direction,
            decoration: editFormData.value.decoration,
            rent: parseFloat(editFormData.value.rent),
            deposit: parseFloat(editFormData.value.deposit),
            air_conditioner: editFormData.value.airConditioner,
            refrigerator: editFormData.value.refrigerator,
            washer: editFormData.value.washer,
            tv: editFormData.value.tv,
            wifi: editFormData.value.wifi,
            parking: editFormData.value.parking,
            gas: editFormData.value.gas,
            water_heater: editFormData.value.waterHeater,
            images: JSON.stringify(editFormData.value.images),
            landlord_id: editingProperty.value.landlord_id,
            blockchain_address: editingProperty.value.blockchain_address
        };
        
        // 调用后端API更新房源
        const response = await fetch('http://localhost:8080/api/properties/update', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(propertyData)
        });
        
        const result = await response.json();
        
        if (result.code === 200) {
            // 调用智能合约更新链上数据
            if (web3Connected.value && propertyContract) {
                try {
                    // 计算数据哈希
                    const dataToHash = propertyData.title + propertyData.area + propertyData.address + propertyData.description + 
                        propertyData.house_type + propertyData.area_size + propertyData.direction + propertyData.decoration + 
                        propertyData.rent + propertyData.deposit + propertyData.rent_type + 
                        propertyData.air_conditioner + propertyData.refrigerator + propertyData.washer + 
                        propertyData.tv + propertyData.wifi + propertyData.parking + propertyData.gas + 
                        propertyData.water_heater + editingProperty.value.landlord_id + editingProperty.value.blockchain_address;
                    
                    // 调用合约更新房源
                    const tx = await propertyContract.methods.updateProperty(editingProperty.value.id, result.data.data_hash)
                        .send({ 
                            from: currentAccount.value,
                            gas: 3000000 // 增加gas限制
                        });
                    
                    console.log('智能合约上链成功:', tx.transactionHash);
                    
                    // 更新交易哈希到数据库
                    await fetch('http://localhost:8080/api/properties/update-transaction-hash', {
                        method: 'POST',
                        headers: {
                            'Content-Type': 'application/json'
                        },
                        body: JSON.stringify({
                            id: editingProperty.value.id,
                            transaction_hash: tx.transactionHash
                        })
                    });
                } catch (error) {
                    console.error('智能合约上链失败:', error);
                    // 上链失败不影响房源更新，只是记录错误
                }
            }
            
            showMessage('编辑房源成功');
            // 重新获取房源列表
            await fetchProperties();
            // 关闭编辑模态框
            closeEditModal();
        } else {
            console.error('编辑房源失败:', result.message);
            showMessage('编辑房源失败: ' + result.message, 'error');
        }
    } catch (error) {
        console.error('编辑房源失败:', error);
        showMessage('编辑房源失败: ' + error.message, 'error');
    } finally {
        isEditLoading.value = false;
    }
};

// 确认删除房源
const confirmDeleteProperty = (property) => {
    propertyToDelete.value = property;
    showDeleteModal.value = true;
};

// 关闭删除确认模态框
const closeDeleteModal = () => {
    showDeleteModal.value = false;
    propertyToDelete.value = null;
};

// 删除房源
const deleteProperty = async () => {
    if (!propertyToDelete.value) return;
    
    isDeleteLoading.value = true;
    
    try {
        // 调用后端API删除房源
        const response = await fetch(`http://localhost:8080/api/properties/delete/${propertyToDelete.value.id}`, {
            method: 'DELETE'
        });
        
        const result = await response.json();
        
        if (result.code === 200) {
            // 重新获取房源列表
            await fetchProperties();
            // 关闭删除确认模态框
            closeDeleteModal();
            // 显示成功信息
            showMessage('房源删除成功');
        } else {
            showMessage('删除房源失败: ' + result.message, 'error');
        }
    } catch (error) {
        console.error('删除房源失败:', error);
        showMessage('删除房源失败，请稍后重试', 'error');
    } finally {
        isDeleteLoading.value = false;
    }
};

// 分页相关
const currentPage = ref(1);
const itemsPerPage = ref(6);
const totalPages = ref(1);

// 处理搜索
const handleSearch = () => {
    filterProperties();
};

// 按状态过滤
const filterByStatus = (status) => {
    selectedStatus.value = status;
    filterProperties();
};

// 过滤房源
const filterProperties = () => {
    let filtered = [...properties.value];
    
    // 按关键词搜索
    if (searchKeyword.value) {
        const keyword = searchKeyword.value.toLowerCase();
        filtered = filtered.filter(property => 
            property.title.toLowerCase().includes(keyword) ||
            property.address.toLowerCase().includes(keyword) ||
            property.description.toLowerCase().includes(keyword)
        );
    }
    
    // 按状态过滤
    if (selectedStatus.value !== 'all') {
        filtered = filtered.filter(property => property.status === selectedStatus.value);
    }
    
    // 按区域过滤
    if (selectedArea.value !== 'all') {
        filtered = filtered.filter(property => property.area === selectedArea.value);
    }
    
    filteredProperties.value = filtered;
    updatePagination();
};

// 更新分页信息
const updatePagination = () => {
    currentPage.value = 1;
    totalPages.value = Math.ceil(filteredProperties.value.length / itemsPerPage.value);
};

// 获取当前页的房源
const getCurrentPageItems = () => {
    const startIndex = (currentPage.value - 1) * itemsPerPage.value;
    const endIndex = startIndex + itemsPerPage.value;
    return filteredProperties.value.slice(startIndex, endIndex);
};

// 切换页码
const changePage = (page) => {
    if (page >= 1 && page <= totalPages.value) {
        currentPage.value = page;
    }
};

// 映射函数
const getDirectionText = (direction) => {
    const directionMap = {
        'east': '东',
        'south': '南',
        'west': '西',
        'north': '北',
        'northeast': '东北',
        'southeast': '东南',
        'northwest': '西北',
        'southwest': '西南'
    };
    return directionMap[direction] || direction;
};

// 装修情况映射
const getDecorationText = (decoration) => {
    const decorationMap = {
        'rough': '毛坯',
        'simple': '简装',
        'medium': '中装',
        'luxury': '精装'
    };
    return decorationMap[decoration] || decoration;
};

// 租赁方式映射
const getRentTypeText = (rentType) => {
    const rentTypeMap = {
        'whole': '整租',
        'shared': '合租',
        'short': '短租'
    };
    return rentTypeMap[rentType] || rentType;
};

// 解析图片数据
const parseImages = (imagesData) => {
    if (!imagesData) return [];
    try {
        // 尝试解析为JSON数组
        const images = JSON.parse(imagesData);
        return Array.isArray(images) ? images : [];
    } catch (error) {
        console.error('解析图片数据失败:', error);
        return [];
    }
};

// 获取房源列表
const fetchProperties = async () => {
    loadingProperties.value = true;
    try {
        const response = await fetch('http://localhost:8080/api/properties');
        if (!response.ok) {
            throw new Error('获取房源列表失败');
        }
        const data = await response.json();
        if (data.code === 200) {
            properties.value = data.data || [];
            console.log('获取房源列表成功，共', properties.value.length, '条');
            // 过滤房源
            filterProperties();
        } else {
            console.error('获取房源列表失败:', data.message);
        }
    } catch (error) {
        console.error('获取房源列表失败:', error);
    } finally {
        loadingProperties.value = false;
    }
};

// 组件挂载时获取房源列表
onMounted(async () => {
    // 加载智能合约
    await loadContract();
    // 获取房源列表
    await fetchProperties();
});
</script>

<style scoped>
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

/* 房源管理 */
.property-management {
    background: #ffffff;
    border-radius: 10px;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
    padding: 25px;
}

.search-box {
    display: flex;
    gap: 10px;
    margin-bottom: 20px;
    flex-wrap: wrap;
}

.search-box input,
.search-box select {
    padding: 10px;
    border: 1px solid #e0e0e0;
    border-radius: 6px;
    font-size: 14px;
}

.search-box input {
    flex: 1;
    min-width: 200px;
}

.btn {
    padding: 10px 20px;
    border: none;
    border-radius: 6px;
    font-size: 14px;
    font-weight: 500;
    cursor: pointer;
    transition: all 0.3s ease;
}

.btn-primary {
    background: linear-gradient(135deg, #3a86ff 0%, #00b4d8 100%);
    color: white;
}

.btn-secondary {
    background: #f5f7fa;
    color: #333;
    border: 1px solid #e0e0e0;
}

.btn-sm {
    padding: 5px 10px;
    font-size: 12px;
}

.btn-danger {
    background: #ff6b6b;
    color: white;
}

/* 房源网格 */
.property-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
    gap: 20px;
    margin-bottom: 20px;
}

.property-card {
    background: #ffffff;
    border: 1px solid #e0e0e0;
    border-radius: 10px;
    overflow: hidden;
    transition: all 0.3s ease;
}

.property-card:hover {
    transform: translateY(-5px);
    box-shadow: 0 5px 20px rgba(0, 0, 0, 0.15);
}

.property-image {
    width: 100%;
    height: 200px;
    background: #f5f7fa;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #999;
    font-size: 40px;
}

.property-image img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    border-radius: 6px;
}

.property-info {
    padding: 20px;
    position: relative;
}

.property-info h3 {
    font-size: 16px;
    font-weight: 600;
    margin-bottom: 10px;
    color: #333;
}

.property-details {
    display: flex;
    gap: 15px;
    margin-bottom: 15px;
    font-size: 14px;
    color: #666;
}

.property-price {
    font-size: 18px;
    font-weight: 600;
    color: #3a86ff;
    margin-bottom: 15px;
}

.property-tags {
    display: flex;
    gap: 8px;
    margin-bottom: 15px;
    flex-wrap: wrap;
}

.tag {
    padding: 4px 12px;
    border-radius: 20px;
    font-size: 12px;
    background: #f0f8ff;
    color: #3a86ff;
}

.property-landlord {
    font-size: 12px;
    color: #666;
    margin-bottom: 10px;
}

.property-status {
    position: absolute;
    top: 20px;
    right: 20px;
    padding: 4px 12px;
    border-radius: 20px;
    font-size: 12px;
    font-weight: 500;
}

.status-rented {
    background: rgba(39, 174, 96, 0.1);
    color: #27ae60;
}

.status-vacant {
    background: rgba(255, 159, 64, 0.1);
    color: #ff9f40;
}

.status-pending {
    background: rgba(255, 159, 64, 0.1);
    color: #ff9f40;
}

.status-rejected {
    background: rgba(231, 76, 60, 0.1);
    color: #e74c3c;
}

.property-actions {
    display: flex;
    gap: 10px;
    margin-top: 15px;
}

/* 分页 */
.pagination {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 10px;
    margin-top: 30px;
    padding-top: 20px;
    border-top: 1px solid #e0e0e0;
}

.pagination .btn {
    padding: 6px 12px;
    font-size: 14px;
}

.pagination .btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
}

.pagination .page-info {
    font-size: 14px;
    color: #666;
    margin: 0 10px;
}

.pagination .btn-active {
    background: linear-gradient(135deg, #3a86ff 0%, #00b4d8 100%);
    color: white;
}

/* 加载状态 */
.loading-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 60px 0;
    color: #666;
}

.loading-spinner {
    width: 40px;
    height: 40px;
    border: 3px solid #f3f3f3;
    border-top: 3px solid #3a86ff;
    border-radius: 50%;
    animation: spin 1s linear infinite;
    margin-bottom: 15px;
}

@keyframes spin {
    0% { transform: rotate(0deg); }
    100% { transform: rotate(360deg); }
}

/* 空状态 */
.empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 60px 0;
    color: #666;
    text-align: center;
}

.empty-icon {
    font-size: 60px;
    margin-bottom: 20px;
}

.empty-state h3 {
    font-size: 18px;
    font-weight: 600;
    margin-bottom: 10px;
    color: #333;
}

.empty-state p {
    font-size: 14px;
    color: #999;
}

/* 模态框 */
.modal-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background: rgba(0, 0, 0, 0.5);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
}

.modal-content {
    background: #ffffff;
    border-radius: 10px;
    box-shadow: 0 5px 20px rgba(0, 0, 0, 0.2);
    width: 90%;
    max-width: 600px;
    max-height: 80vh;
    overflow-y: auto;
}

.modal-content-large {
    max-width: 800px;
}

.modal-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 20px;
    border-bottom: 1px solid #e0e0e0;
}

.modal-header h2 {
    font-size: 20px;
    font-weight: 600;
    margin: 0;
    color: #333;
}

.close-btn {
    background: none;
    border: none;
    font-size: 24px;
    cursor: pointer;
    color: #999;
    padding: 0;
    width: 30px;
    height: 30px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 50%;
    transition: all 0.3s ease;
}

.close-btn:hover {
    background: #f5f7fa;
    color: #333;
}

.modal-body {
    padding: 20px;
}

.modal-footer {
    padding: 20px;
    border-top: 1px solid #e0e0e0;
    display: flex;
    justify-content: flex-end;
    gap: 10px;
}

/* 房源详情样式 */
.property-detail-images {
    margin-bottom: 25px;
}

.image-carousel {
    width: 100%;
    height: 300px;
    background: #f5f7fa;
    border-radius: 10px;
    overflow: hidden;
    display: flex;
    align-items: center;
    justify-content: center;
}

.carousel-container {
    width: 100%;
    height: 100%;
    position: relative;
}

.carousel-controls {
    position: absolute;
    top: 50%;
    left: 0;
    right: 0;
    transform: translateY(-50%);
    display: flex;
    justify-content: space-between;
    padding: 0 20px;
    z-index: 10;
}

.carousel-btn {
    background: rgba(0, 0, 0, 0.5);
    color: white;
    border: none;
    border-radius: 50%;
    width: 40px;
    height: 40px;
    font-size: 20px;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    transition: all 0.3s ease;
}

.carousel-btn:hover {
    background: rgba(0, 0, 0, 0.7);
    transform: scale(1.1);
}

.carousel-image {
    width: 100%;
    height: 100%;
    object-fit: cover;
    transition: all 0.3s ease;
}

.carousel-indicators {
    position: absolute;
    bottom: 20px;
    left: 0;
    right: 0;
    display: flex;
    justify-content: center;
    gap: 10px;
    z-index: 10;
}

.carousel-indicators span {
    width: 10px;
    height: 10px;
    border-radius: 50%;
    background: rgba(255, 255, 255, 0.5);
    cursor: pointer;
    transition: all 0.3s ease;
}

.carousel-indicators span.active {
    background: white;
    transform: scale(1.2);
}

.no-image {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    height: 100%;
    color: #999;
}

.no-image span {
    font-size: 60px;
    margin-bottom: 15px;
}

.no-image p {
    font-size: 16px;
    margin: 0;
}

.property-detail-section {
    margin-bottom: 25px;
    padding-bottom: 20px;
    border-bottom: 1px solid #f0f0f0;
}

.property-detail-section:last-child {
    border-bottom: none;
    margin-bottom: 0;
    padding-bottom: 0;
}

.property-detail-section h3 {
    font-size: 16px;
    font-weight: 600;
    margin-bottom: 15px;
    color: #333;
}

.detail-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: 15px;
}

.detail-item {
    display: flex;
    flex-direction: column;
    gap: 5px;
}

.detail-item label {
    font-size: 14px;
    color: #666;
    font-weight: 500;
}

.detail-item span {
    font-size: 14px;
    color: #333;
    line-height: 1.4;
}

.hash-value {
    font-family: 'Courier New', Courier, monospace;
    font-size: 12px;
    color: #666;
    word-break: break-all;
}

.facility-list {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
}

.facility-badge {
    padding: 6px 12px;
    border-radius: 20px;
    font-size: 14px;
    background: #f0f8ff;
    color: #3a86ff;
}

.no-facilities {
    color: #999;
    font-size: 14px;
}

.status-badge-pending {
    background: rgba(255, 159, 64, 0.1);
    color: #ff9f40;
    padding: 4px 12px;
    border-radius: 20px;
    font-size: 12px;
    font-weight: 500;
}

.status-badge-published {
    background: rgba(255, 159, 64, 0.1);
    color: #ff9f40;
    padding: 4px 12px;
    border-radius: 20px;
    font-size: 12px;
    font-weight: 500;
}

.status-badge-rented {
    background: rgba(39, 174, 96, 0.1);
    color: #27ae60;
    padding: 4px 12px;
    border-radius: 20px;
    font-size: 12px;
    font-weight: 500;
}

.status-badge-rejected {
    background: rgba(231, 76, 60, 0.1);
    color: #e74c3c;
    padding: 4px 12px;
    border-radius: 20px;
    font-size: 12px;
    font-weight: 500;
}

/* 按钮样式补充 */
.btn-success {
    background: #27ae60;
    color: white;
}

.btn-info {
    background: #3498db;
    color: white;
}

/* 表单样式 */
.form-section {
    margin-bottom: 25px;
    padding-bottom: 20px;
    border-bottom: 1px solid #f0f0f0;
}

.form-section h3 {
    font-size: 16px;
    font-weight: 600;
    margin-bottom: 15px;
    color: #333;
}

.form-row {
    display: flex;
    gap: 15px;
    margin-bottom: 15px;
    flex-wrap: wrap;
}

.form-group {
    flex: 1;
    min-width: 200px;
}

.form-group label {
    display: block;
    margin-bottom: 5px;
    font-size: 14px;
    font-weight: 500;
    color: #666;
}

.form-group input,
.form-group select,
.form-group textarea {
    width: 100%;
    padding: 10px;
    border: 1px solid #e0e0e0;
    border-radius: 6px;
    font-size: 14px;
    transition: border-color 0.3s ease;
}

.form-group input:focus,
.form-group select:focus,
.form-group textarea:focus {
    outline: none;
    border-color: #3a86ff;
    box-shadow: 0 0 0 2px rgba(58, 134, 255, 0.1);
}

/* 配套设施 */
.facility-checkboxes {
    display: flex;
    flex-wrap: wrap;
    gap: 20px;
}

.facility-checkboxes label {
    display: flex;
    align-items: center;
    gap: 5px;
    font-size: 14px;
    color: #666;
    cursor: pointer;
}

.facility-checkboxes input[type="checkbox"] {
    width: auto;
    margin: 0;
}

/* 图片上传 */
.image-upload {
    margin-top: 10px;
}

.upload-area {
    border: 2px dashed #e0e0e0;
    border-radius: 10px;
    padding: 40px 20px;
    text-align: center;
    cursor: pointer;
    transition: all 0.3s ease;
    margin-bottom: 20px;
}

.upload-area:hover {
    border-color: #3a86ff;
    background: rgba(58, 134, 255, 0.05);
}

.upload-icon {
    font-size: 40px;
    margin-bottom: 10px;
    display: block;
}

.upload-area p {
    margin: 5px 0;
    color: #666;
    font-size: 14px;
}

.upload-hint {
    font-size: 12px;
    color: #999;
}

.upload-area input[type="file"] {
    display: none;
}

/* 图片预览 */
.image-preview {
    margin-top: 20px;
}

.image-preview h4 {
    font-size: 14px;
    font-weight: 600;
    margin-bottom: 10px;
    color: #333;
}

.preview-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
    gap: 10px;
}

.preview-item {
    position: relative;
    border-radius: 6px;
    overflow: hidden;
    border: 1px solid #e0e0e0;
}

.preview-image {
    width: 100%;
    height: 100px;
    object-fit: cover;
    display: block;
}

.remove-image {
    position: absolute;
    top: 5px;
    right: 5px;
    background: rgba(255, 255, 255, 0.9);
    border: none;
    border-radius: 50%;
    width: 20px;
    height: 20px;
    font-size: 14px;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #666;
    transition: all 0.3s ease;
}

.remove-image:hover {
    background: #ff6b6b;
    color: white;
}
</style>