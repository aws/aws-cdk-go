package awsecs


// Properties for defining a `CfnClusterCapacityProviderAssociations`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnClusterCapacityProviderAssociationsProps := &CfnClusterCapacityProviderAssociationsProps{
//   	Cluster: jsii.String("cluster"),
//   	DefaultCapacityProviderStrategy: &[]interface{}{
//   		&CapacityProviderStrategyProperty{
//   			CapacityProvider: jsii.String("capacityProvider"),
//
//   			// the properties below are optional
//   			Base: jsii.Number(123),
//   			Weight: jsii.Number(123),
//   		},
//   	},
//
//   	// the properties below are optional
//   	CapacityProviders: &[]interface{}{
//   		jsii.String("capacityProviders"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ecs-clustercapacityproviderassociations.html
//
type CfnClusterCapacityProviderAssociationsProps struct {
	// The cluster the capacity provider association is the target of.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ecs-clustercapacityproviderassociations.html#cfn-ecs-clustercapacityproviderassociations-cluster
	//
	Cluster interface{} `field:"required" json:"cluster" yaml:"cluster"`
	// The default capacity provider strategy to associate with the cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ecs-clustercapacityproviderassociations.html#cfn-ecs-clustercapacityproviderassociations-defaultcapacityproviderstrategy
	//
	DefaultCapacityProviderStrategy interface{} `field:"required" json:"defaultCapacityProviderStrategy" yaml:"defaultCapacityProviderStrategy"`
	// The capacity providers to associate with the cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ecs-clustercapacityproviderassociations.html#cfn-ecs-clustercapacityproviderassociations-capacityproviders
	//
	CapacityProviders *[]interface{} `field:"optional" json:"capacityProviders" yaml:"capacityProviders"`
}

