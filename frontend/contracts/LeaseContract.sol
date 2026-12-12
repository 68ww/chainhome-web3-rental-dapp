// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract LeaseContract {
    // 租赁状态枚举
    enum LeaseStatus {
        Pending,    // 待支付
        Active,     // 已激活
        Expired,    // 已过期
        Terminated  // 已终止
    }

    // 租赁合约结构体
    struct Lease {
        uint256 id;
        uint256 propertyId;
        address tenant;
        address landlord;
        uint256 rentAmount;
        uint256 depositAmount;
        uint256 startDate;
        uint256 endDate;
        LeaseStatus status;
        bool exists;
    }

    // 合约ID计数器
    uint256 private leaseIdCounter;
    
    // 合约映射，通过ID映射到合约信息
    mapping(uint256 => Lease) private leases;
    
    // 房源合约映射，通过房源ID映射到合约ID
    mapping(uint256 => uint256) private propertyLeases;
    
    // 租客合约映射，通过租客地址映射到其所有合约ID
    mapping(address => uint256[]) private tenantLeases;
    
    // 房东合约映射，通过房东地址映射到其所有合约ID
    mapping(address => uint256[]) private landlordLeases;

    // 事件
    event LeaseCreated(uint256 indexed id, uint256 indexed propertyId, address indexed tenant, address landlord, uint256 rentAmount, uint256 depositAmount, uint256 startDate, uint256 endDate, uint256 timestamp);
    event LeaseStatusUpdated(uint256 indexed id, LeaseStatus oldStatus, LeaseStatus newStatus, uint256 timestamp);
    event PaymentReceived(uint256 indexed leaseId, address indexed tenant, uint256 amount, uint256 timestamp);
    event DepositRefunded(uint256 indexed leaseId, address indexed tenant, uint256 amount, uint256 timestamp);

    // 创建租赁合约
    function createLease(
        uint256 _propertyId,
        address _tenant,
        address _landlord,
        uint256 _rentAmount,
        uint256 _depositAmount,
        uint256 _startDate,
        uint256 _endDate
    ) external returns (uint256) {
        leaseIdCounter++;
        uint256 leaseId = leaseIdCounter;
        
        leases[leaseId] = Lease({
            id: leaseId,
            propertyId: _propertyId,
            tenant: _tenant,
            landlord: _landlord,
            rentAmount: _rentAmount,
            depositAmount: _depositAmount,
            startDate: _startDate,
            endDate: _endDate,
            status: LeaseStatus.Pending,
            exists: true
        });
        
        propertyLeases[_propertyId] = leaseId;
        tenantLeases[_tenant].push(leaseId);
        landlordLeases[_landlord].push(leaseId);
        
        emit LeaseCreated(leaseId, _propertyId, _tenant, _landlord, _rentAmount, _depositAmount, _startDate, _endDate, block.timestamp);
        return leaseId;
    }

    // 支付租金和押金
    function payLease(uint256 _leaseId) external payable {
        require(leases[_leaseId].exists, "Lease does not exist");
        require(leases[_leaseId].tenant == msg.sender, "Only tenant can pay");
        require(leases[_leaseId].status == LeaseStatus.Pending, "Lease is not in pending status");
        
        uint256 totalAmount = leases[_leaseId].rentAmount + leases[_leaseId].depositAmount;
        require(msg.value >= totalAmount, "Insufficient payment");
        
        // 激活合约
        leases[_leaseId].status = LeaseStatus.Active;
        
        // 转账给房东（租金）
        payable(leases[_leaseId].landlord).transfer(leases[_leaseId].rentAmount);
        
        emit PaymentReceived(_leaseId, msg.sender, msg.value, block.timestamp);
        emit LeaseStatusUpdated(_leaseId, LeaseStatus.Pending, LeaseStatus.Active, block.timestamp);
    }

    // 退还押金
    function refundDeposit(uint256 _leaseId) external {
        require(leases[_leaseId].exists, "Lease does not exist");
        require(leases[_leaseId].landlord == msg.sender, "Only landlord can refund deposit");
        require(leases[_leaseId].status == LeaseStatus.Active, "Lease is not active");
        
        // 转账押金给租客
        payable(leases[_leaseId].tenant).transfer(leases[_leaseId].depositAmount);
        
        // 更新合约状态
        leases[_leaseId].status = LeaseStatus.Expired;
        
        emit DepositRefunded(_leaseId, leases[_leaseId].tenant, leases[_leaseId].depositAmount, block.timestamp);
        emit LeaseStatusUpdated(_leaseId, LeaseStatus.Active, LeaseStatus.Expired, block.timestamp);
    }

    // 终止合约
    function terminateLease(uint256 _leaseId) external {
        require(leases[_leaseId].exists, "Lease does not exist");
        require(leases[_leaseId].status == LeaseStatus.Active, "Lease is not active");
        require(leases[_leaseId].tenant == msg.sender || leases[_leaseId].landlord == msg.sender, "Only tenant or landlord can terminate");
        
        // 更新合约状态
        leases[_leaseId].status = LeaseStatus.Terminated;
        
        emit LeaseStatusUpdated(_leaseId, LeaseStatus.Active, LeaseStatus.Terminated, block.timestamp);
    }

    // 激活合约（支付后调用）
    function activateLease(uint256 _leaseId) external {
        require(leases[_leaseId].exists, "Lease does not exist");
        require(leases[_leaseId].status == LeaseStatus.Pending, "Lease is not in pending status");
        require(leases[_leaseId].tenant == msg.sender, "Only tenant can activate");
        
        // 更新合约状态
        leases[_leaseId].status = LeaseStatus.Active;
        
        emit LeaseStatusUpdated(_leaseId, LeaseStatus.Pending, LeaseStatus.Active, block.timestamp);
    }

    // 获取合约信息
    function getLease(uint256 _leaseId) external view returns (
        uint256 id,
        uint256 propertyId,
        address tenant,
        address landlord,
        uint256 rentAmount,
        uint256 depositAmount,
        uint256 startDate,
        uint256 endDate,
        LeaseStatus status
    ) {
        require(leases[_leaseId].exists, "Lease does not exist");
        
        Lease memory lease = leases[_leaseId];
        return (
            lease.id,
            lease.propertyId,
            lease.tenant,
            lease.landlord,
            lease.rentAmount,
            lease.depositAmount,
            lease.startDate,
            lease.endDate,
            lease.status
        );
    }

    // 获取租客的所有合约ID
    function getTenantLeases() external view returns (uint256[] memory) {
        return tenantLeases[msg.sender];
    }

    // 获取房东的所有合约ID
    function getLandlordLeases() external view returns (uint256[] memory) {
        return landlordLeases[msg.sender];
    }

    // 获取房源的合约ID
    function getPropertyLease(uint256 _propertyId) external view returns (uint256) {
        return propertyLeases[_propertyId];
    }
}
