// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract RentalApplicationContract {
    // 申请状态枚举
    enum ApplicationStatus {
        Pending,    // 待审核
        Approved,   // 已通过
        Rejected,   // 已拒绝
        Cancelled   // 已撤销
    }

    // 租赁申请结构体
    struct RentalApplication {
        uint256 id;
        uint256 propertyId;
        address tenant;
        string dataHash;
        ApplicationStatus status;
        uint256 timestamp;
        bool exists;
    }

    // 申请ID计数器
    uint256 private applicationIdCounter;
    
    // 申请映射，通过ID映射到申请信息
    mapping(uint256 => RentalApplication) private applications;
    
    // 房源申请映射，通过房源ID映射到其所有申请ID
    mapping(uint256 => uint256[]) private propertyApplications;
    
    // 租客申请映射，通过租客地址映射到其所有申请ID
    mapping(address => uint256[]) private tenantApplications;

    // 事件
    event ApplicationCreated(uint256 indexed id, uint256 indexed propertyId, address indexed tenant, string dataHash, ApplicationStatus status, uint256 timestamp);
    event ApplicationStatusUpdated(uint256 indexed id, ApplicationStatus oldStatus, ApplicationStatus newStatus, uint256 timestamp);

    // 创建租赁申请
    function createApplication(uint256 _propertyId, string memory _dataHash) external returns (uint256) {
        applicationIdCounter++;
        uint256 applicationId = applicationIdCounter;
        
        applications[applicationId] = RentalApplication({
            id: applicationId,
            propertyId: _propertyId,
            tenant: msg.sender,
            dataHash: _dataHash,
            status: ApplicationStatus.Pending,
            timestamp: block.timestamp,
            exists: true
        });
        
        propertyApplications[_propertyId].push(applicationId);
        tenantApplications[msg.sender].push(applicationId);
        
        emit ApplicationCreated(applicationId, _propertyId, msg.sender, _dataHash, ApplicationStatus.Pending, block.timestamp);
        return applicationId;
    }

    // 更新申请状态
    function updateApplicationStatus(uint256 _applicationId, ApplicationStatus _newStatus) external {
        require(applications[_applicationId].exists, "Application does not exist");
        
        // 只有发起申请的租客才能将状态更新为已撤销
        if (_newStatus == ApplicationStatus.Cancelled) {
            require(msg.sender == applications[_applicationId].tenant, "Only the tenant who created the application can cancel it");
        }
        
        ApplicationStatus oldStatus = applications[_applicationId].status;
        applications[_applicationId].status = _newStatus;
        applications[_applicationId].timestamp = block.timestamp;
        
        emit ApplicationStatusUpdated(_applicationId, oldStatus, _newStatus, block.timestamp);
    }

    // 获取申请信息
    function getApplication(uint256 _applicationId) external view returns (
        uint256 id,
        uint256 propertyId,
        address tenant,
        string memory dataHash,
        ApplicationStatus status,
        uint256 timestamp
    ) {
        require(applications[_applicationId].exists, "Application does not exist");
        
        RentalApplication memory application = applications[_applicationId];
        return (
            application.id,
            application.propertyId,
            application.tenant,
            application.dataHash,
            application.status,
            application.timestamp
        );
    }

    // 获取房源的所有申请ID
    function getPropertyApplications(uint256 _propertyId) external view returns (uint256[] memory) {
        return propertyApplications[_propertyId];
    }

    // 获取租客的所有申请ID
    function getTenantApplications() external view returns (uint256[] memory) {
        return tenantApplications[msg.sender];
    }

    // 验证申请数据哈希
    function verifyApplication(uint256 _applicationId, string memory _dataHash) external view returns (bool) {
        require(applications[_applicationId].exists, "Application does not exist");
        return keccak256(abi.encodePacked(applications[_applicationId].dataHash)) == keccak256(abi.encodePacked(_dataHash));
    }
}