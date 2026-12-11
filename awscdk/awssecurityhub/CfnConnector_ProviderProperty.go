package awssecurityhub


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   providerProperty := &ProviderProperty{
//   	Azure: &AzureProviderConfigurationProperty{
//   		AwsConfigConnectorArn: jsii.String("awsConfigConnectorArn"),
//   		AzureRegions: &[]*string{
//   			jsii.String("azureRegions"),
//   		},
//   		ScopeConfiguration: &AzureScopeConfigurationProperty{
//   			ScopeType: jsii.String("scopeType"),
//
//   			// the properties below are optional
//   			ScopeValues: &[]*string{
//   				jsii.String("scopeValues"),
//   			},
//   		},
//   	},
//   	Gcp: &GcpProviderConfigurationProperty{
//   		AwsConfigConnectorArn: jsii.String("awsConfigConnectorArn"),
//   		GcpRegions: &[]*string{
//   			jsii.String("gcpRegions"),
//   		},
//   		ScopeConfiguration: &GcpScopeConfigurationProperty{
//   			ScopeType: jsii.String("scopeType"),
//
//   			// the properties below are optional
//   			ScopeValues: &[]*string{
//   				jsii.String("scopeValues"),
//   			},
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-provider.html
//
type CfnConnector_ProviderProperty struct {
	// The configuration for connecting to an Azure environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-provider.html#cfn-securityhub-connector-provider-azure
	//
	Azure interface{} `field:"optional" json:"azure" yaml:"azure"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-provider.html#cfn-securityhub-connector-provider-gcp
	//
	Gcp interface{} `field:"optional" json:"gcp" yaml:"gcp"`
}

