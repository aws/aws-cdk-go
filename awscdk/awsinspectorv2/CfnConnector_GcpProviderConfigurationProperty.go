package awsinspectorv2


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
//   	ScopeConfiguration: &GcpScopeConfigurationMapProperty{
//   		ContainerImageScanning: &ScopeConfigurationProperty{
//   			ScopeType: jsii.String("scopeType"),
//
//   			// the properties below are optional
//   			ScopeValues: &[]*string{
//   				jsii.String("scopeValues"),
//   			},
//   			State: jsii.String("state"),
//   			StateReason: jsii.String("stateReason"),
//   		},
//   		ServerlessScanning: &ScopeConfigurationProperty{
//   			ScopeType: jsii.String("scopeType"),
//
//   			// the properties below are optional
//   			ScopeValues: &[]*string{
//   				jsii.String("scopeValues"),
//   			},
//   			State: jsii.String("state"),
//   			StateReason: jsii.String("stateReason"),
//   		},
//   		VmScanning: &ScopeConfigurationProperty{
//   			ScopeType: jsii.String("scopeType"),
//
//   			// the properties below are optional
//   			ScopeValues: &[]*string{
//   				jsii.String("scopeValues"),
//   			},
//   			State: jsii.String("state"),
//   			StateReason: jsii.String("stateReason"),
//   		},
//   	},
//
//   	// the properties below are optional
//   	AutoInstallVmScanner: jsii.Boolean(false),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-connector-gcpproviderconfiguration.html
//
type CfnConnector_GcpProviderConfigurationProperty struct {
	// The ARN of the AWS Config connector used for GCP resource discovery.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-connector-gcpproviderconfiguration.html#cfn-inspectorv2-connector-gcpproviderconfiguration-awsconfigconnectorarn
	//
	AwsConfigConnectorArn *string `field:"required" json:"awsConfigConnectorArn" yaml:"awsConfigConnectorArn"`
	// List of GCP regions to scan (e.g. us-central1).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-connector-gcpproviderconfiguration.html#cfn-inspectorv2-connector-gcpproviderconfiguration-gcpregions
	//
	GcpRegions *[]*string `field:"required" json:"gcpRegions" yaml:"gcpRegions"`
	// Defines which GCP resource types to scan and at what scope level.
	//
	// GCP supports multiple capabilities per connector.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-connector-gcpproviderconfiguration.html#cfn-inspectorv2-connector-gcpproviderconfiguration-scopeconfiguration
	//
	ScopeConfiguration interface{} `field:"required" json:"scopeConfiguration" yaml:"scopeConfiguration"`
	// Whether to automatically install the VM scanner.
	//
	// Defaults to true.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-connector-gcpproviderconfiguration.html#cfn-inspectorv2-connector-gcpproviderconfiguration-autoinstallvmscanner
	//
	// Default: - true.
	//
	AutoInstallVmScanner interface{} `field:"optional" json:"autoInstallVmScanner" yaml:"autoInstallVmScanner"`
}

