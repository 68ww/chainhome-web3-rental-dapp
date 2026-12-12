const PropertyContract = artifacts.require("PropertyContract");
const RentalApplicationContract = artifacts.require("RentalApplicationContract");
const LeaseContract = artifacts.require("LeaseContract");

module.exports = function(deployer) {
  // 部署PropertyContract合约
  deployer.deploy(PropertyContract)
    .then(function(instance) {
      console.log("PropertyContract deployed at:", instance.address);
      // 部署RentalApplicationContract合约
      return deployer.deploy(RentalApplicationContract);
    })
    .then(function(instance) {
      console.log("RentalApplicationContract deployed at:", instance.address);
      // 部署LeaseContract合约
      return deployer.deploy(LeaseContract);
    })
    .then(function(instance) {
      console.log("LeaseContract deployed at:", instance.address);
    });
};
