package awsamplifygen3


// An Amazon Aurora DSQL cluster integration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   dsqlConfigurationProperty := &DsqlConfigurationProperty{
//   	ClusterArn: jsii.String("clusterArn"),
//   	DatabaseUser: jsii.String("databaseUser"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-integrationconfiguration-dsqlconfiguration.html
//
type CfnIntegrationConfigurationPropsMixin_DsqlConfigurationProperty struct {
	// The ARN of the Aurora DSQL cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-integrationconfiguration-dsqlconfiguration.html#cfn-amplifygen3-integrationconfiguration-dsqlconfiguration-clusterarn
	//
	ClusterArn *string `field:"optional" json:"clusterArn" yaml:"clusterArn"`
	// The database user that apps connect as.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-integrationconfiguration-dsqlconfiguration.html#cfn-amplifygen3-integrationconfiguration-dsqlconfiguration-databaseuser
	//
	DatabaseUser *string `field:"optional" json:"databaseUser" yaml:"databaseUser"`
}

