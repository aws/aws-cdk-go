package awsrds

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnDBProxyTargetGroupPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnDBProxyTargetGroupMixinProps := &CfnDBProxyTargetGroupMixinProps{
//   	ConnectionPoolConfigurationInfo: &ConnectionPoolConfigurationInfoFormatProperty{
//   		ConnectionBorrowTimeout: jsii.Number(123),
//   		InitQuery: jsii.String("initQuery"),
//   		MaxConnectionsPercent: jsii.Number(123),
//   		MaxIdleConnectionsPercent: jsii.Number(123),
//   		SessionPinningFilters: &[]*string{
//   			jsii.String("sessionPinningFilters"),
//   		},
//   	},
//   	DbClusterIdentifiers: &[]interface{}{
//   		jsii.String("dbClusterIdentifiers"),
//   	},
//   	DbInstanceIdentifiers: &[]*string{
//   		jsii.String("dbInstanceIdentifiers"),
//   	},
//   	DbProxyName: jsii.String("dbProxyName"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	TargetGroupName: jsii.String("targetGroupName"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rds-dbproxytargetgroup.html
//
type CfnDBProxyTargetGroupMixinProps struct {
	// Displays the settings that control the size and behavior of the connection pool associated with a `DBProxyTarget` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rds-dbproxytargetgroup.html#cfn-rds-dbproxytargetgroup-connectionpoolconfigurationinfo
	//
	ConnectionPoolConfigurationInfo interface{} `field:"optional" json:"connectionPoolConfigurationInfo" yaml:"connectionPoolConfigurationInfo"`
	// One or more DB cluster identifiers.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rds-dbproxytargetgroup.html#cfn-rds-dbproxytargetgroup-dbclusteridentifiers
	//
	DbClusterIdentifiers *[]interface{} `field:"optional" json:"dbClusterIdentifiers" yaml:"dbClusterIdentifiers"`
	// One or more DB instance identifiers.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rds-dbproxytargetgroup.html#cfn-rds-dbproxytargetgroup-dbinstanceidentifiers
	//
	DbInstanceIdentifiers *[]*string `field:"optional" json:"dbInstanceIdentifiers" yaml:"dbInstanceIdentifiers"`
	// The identifier of the `DBProxy` that is associated with the `DBProxyTargetGroup` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rds-dbproxytargetgroup.html#cfn-rds-dbproxytargetgroup-dbproxyname
	//
	DbProxyName interface{} `field:"optional" json:"dbProxyName" yaml:"dbProxyName"`
	// An array of key-value pairs to apply to this resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rds-dbproxytargetgroup.html#cfn-rds-dbproxytargetgroup-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The identifier for the target group.
	//
	// > Currently, this property must be set to `default` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-rds-dbproxytargetgroup.html#cfn-rds-dbproxytargetgroup-targetgroupname
	//
	TargetGroupName *string `field:"optional" json:"targetGroupName" yaml:"targetGroupName"`
}

