package awssecurityhub


// The third-party provider detail for a service configuration.
//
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
//   	JiraCloud: &JiraCloudProviderConfigurationProperty{
//   		ProjectKey: jsii.String("projectKey"),
//   	},
//   	ServiceNow: &ServiceNowProviderConfigurationProperty{
//   		InstanceName: jsii.String("instanceName"),
//   		SecretArn: jsii.String("secretArn"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connectorv2-provider.html
//
type CfnConnectorV2_ProviderProperty struct {
	// The configuration settings required to establish an integration between AWS Security Hub and Azure.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connectorv2-provider.html#cfn-securityhub-connectorv2-provider-azure
	//
	Azure interface{} `field:"optional" json:"azure" yaml:"azure"`
	// The configuration settings required to establish an integration between AWS Security Hub and GCP.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connectorv2-provider.html#cfn-securityhub-connectorv2-provider-gcp
	//
	Gcp interface{} `field:"optional" json:"gcp" yaml:"gcp"`
	// Details about a Jira Cloud integration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connectorv2-provider.html#cfn-securityhub-connectorv2-provider-jiracloud
	//
	JiraCloud interface{} `field:"optional" json:"jiraCloud" yaml:"jiraCloud"`
	// Details about a ServiceNow ITSM integration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connectorv2-provider.html#cfn-securityhub-connectorv2-provider-servicenow
	//
	ServiceNow interface{} `field:"optional" json:"serviceNow" yaml:"serviceNow"`
}

