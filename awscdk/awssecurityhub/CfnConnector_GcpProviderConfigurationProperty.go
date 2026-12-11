package awssecurityhub


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   gcpProviderConfigurationProperty := &GcpProviderConfigurationProperty{
//   	AwsConfigConnectorArn: jsii.String("awsConfigConnectorArn"),
//   	GcpRegions: &[]*string{
//   		jsii.String("gcpRegions"),
//   	},
//   	ScopeConfiguration: &GcpScopeConfigurationProperty{
//   		ScopeType: jsii.String("scopeType"),
//
//   		// the properties below are optional
//   		ScopeValues: &[]*string{
//   			jsii.String("scopeValues"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-gcpproviderconfiguration.html
//
type CfnConnector_GcpProviderConfigurationProperty struct {
	// The ARN of the AWS Config connector used for the GCP integration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-gcpproviderconfiguration.html#cfn-securityhub-connector-gcpproviderconfiguration-awsconfigconnectorarn
	//
	AwsConfigConnectorArn *string `field:"required" json:"awsConfigConnectorArn" yaml:"awsConfigConnectorArn"`
	// The list of GCP regions to include in the connector scope.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-gcpproviderconfiguration.html#cfn-securityhub-connector-gcpproviderconfiguration-gcpregions
	//
	GcpRegions *[]*string `field:"required" json:"gcpRegions" yaml:"gcpRegions"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-gcpproviderconfiguration.html#cfn-securityhub-connector-gcpproviderconfiguration-scopeconfiguration
	//
	ScopeConfiguration interface{} `field:"required" json:"scopeConfiguration" yaml:"scopeConfiguration"`
}

