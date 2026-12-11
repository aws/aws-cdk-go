package awsinspectorv2


// Provider-specific configuration.
//
// Exactly one of Azure or Gcp must be set, matching the top-level Provider field.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   providerConfigurationProperty := &ProviderConfigurationProperty{
//   	Azure: &AzureProviderConfigurationProperty{
//   		AwsConfigConnectorArn: jsii.String("awsConfigConnectorArn"),
//   		AzureRegions: &[]*string{
//   			jsii.String("azureRegions"),
//   		},
//   		ScopeConfiguration: &AzureScopeConfigurationMapProperty{
//   			ContainerImageScanning: &ScopeConfigurationProperty{
//   				ScopeType: jsii.String("scopeType"),
//
//   				// the properties below are optional
//   				ScopeValues: &[]*string{
//   					jsii.String("scopeValues"),
//   				},
//   				State: jsii.String("state"),
//   				StateReason: jsii.String("stateReason"),
//   			},
//   			ServerlessScanning: &ScopeConfigurationProperty{
//   				ScopeType: jsii.String("scopeType"),
//
//   				// the properties below are optional
//   				ScopeValues: &[]*string{
//   					jsii.String("scopeValues"),
//   				},
//   				State: jsii.String("state"),
//   				StateReason: jsii.String("stateReason"),
//   			},
//   			VmScanning: &ScopeConfigurationProperty{
//   				ScopeType: jsii.String("scopeType"),
//
//   				// the properties below are optional
//   				ScopeValues: &[]*string{
//   					jsii.String("scopeValues"),
//   				},
//   				State: jsii.String("state"),
//   				StateReason: jsii.String("stateReason"),
//   			},
//   		},
//
//   		// the properties below are optional
//   		AutoInstallVmScanner: jsii.Boolean(false),
//   	},
//   	Gcp: &GcpProviderConfigurationProperty{
//   		AwsConfigConnectorArn: jsii.String("awsConfigConnectorArn"),
//   		GcpRegions: &[]*string{
//   			jsii.String("gcpRegions"),
//   		},
//   		ScopeConfiguration: &GcpScopeConfigurationMapProperty{
//   			ContainerImageScanning: &ScopeConfigurationProperty{
//   				ScopeType: jsii.String("scopeType"),
//
//   				// the properties below are optional
//   				ScopeValues: &[]*string{
//   					jsii.String("scopeValues"),
//   				},
//   				State: jsii.String("state"),
//   				StateReason: jsii.String("stateReason"),
//   			},
//   			ServerlessScanning: &ScopeConfigurationProperty{
//   				ScopeType: jsii.String("scopeType"),
//
//   				// the properties below are optional
//   				ScopeValues: &[]*string{
//   					jsii.String("scopeValues"),
//   				},
//   				State: jsii.String("state"),
//   				StateReason: jsii.String("stateReason"),
//   			},
//   			VmScanning: &ScopeConfigurationProperty{
//   				ScopeType: jsii.String("scopeType"),
//
//   				// the properties below are optional
//   				ScopeValues: &[]*string{
//   					jsii.String("scopeValues"),
//   				},
//   				State: jsii.String("state"),
//   				StateReason: jsii.String("stateReason"),
//   			},
//   		},
//
//   		// the properties below are optional
//   		AutoInstallVmScanner: jsii.Boolean(false),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-connector-providerconfiguration.html
//
type CfnConnector_ProviderConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-connector-providerconfiguration.html#cfn-inspectorv2-connector-providerconfiguration-azure
	//
	Azure interface{} `field:"optional" json:"azure" yaml:"azure"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-connector-providerconfiguration.html#cfn-inspectorv2-connector-providerconfiguration-gcp
	//
	Gcp interface{} `field:"optional" json:"gcp" yaml:"gcp"`
}

