package awsinspectorv2


// Defines which GCP resource types to scan and at what scope level.
//
// GCP supports multiple capabilities per connector.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   gcpScopeConfigurationMapProperty := &GcpScopeConfigurationMapProperty{
//   	ContainerImageScanning: &ScopeConfigurationProperty{
//   		ScopeType: jsii.String("scopeType"),
//
//   		// the properties below are optional
//   		ScopeValues: &[]*string{
//   			jsii.String("scopeValues"),
//   		},
//   		State: jsii.String("state"),
//   		StateReason: jsii.String("stateReason"),
//   	},
//   	ServerlessScanning: &ScopeConfigurationProperty{
//   		ScopeType: jsii.String("scopeType"),
//
//   		// the properties below are optional
//   		ScopeValues: &[]*string{
//   			jsii.String("scopeValues"),
//   		},
//   		State: jsii.String("state"),
//   		StateReason: jsii.String("stateReason"),
//   	},
//   	VmScanning: &ScopeConfigurationProperty{
//   		ScopeType: jsii.String("scopeType"),
//
//   		// the properties below are optional
//   		ScopeValues: &[]*string{
//   			jsii.String("scopeValues"),
//   		},
//   		State: jsii.String("state"),
//   		StateReason: jsii.String("stateReason"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-connector-gcpscopeconfigurationmap.html
//
type CfnConnector_GcpScopeConfigurationMapProperty struct {
	// Defines the scope of cloud resources to monitor for a specific resource type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-connector-gcpscopeconfigurationmap.html#cfn-inspectorv2-connector-gcpscopeconfigurationmap-containerimagescanning
	//
	ContainerImageScanning interface{} `field:"optional" json:"containerImageScanning" yaml:"containerImageScanning"`
	// Defines the scope of cloud resources to monitor for a specific resource type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-connector-gcpscopeconfigurationmap.html#cfn-inspectorv2-connector-gcpscopeconfigurationmap-serverlessscanning
	//
	ServerlessScanning interface{} `field:"optional" json:"serverlessScanning" yaml:"serverlessScanning"`
	// Defines the scope of cloud resources to monitor for a specific resource type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-connector-gcpscopeconfigurationmap.html#cfn-inspectorv2-connector-gcpscopeconfigurationmap-vmscanning
	//
	VmScanning interface{} `field:"optional" json:"vmScanning" yaml:"vmScanning"`
}

