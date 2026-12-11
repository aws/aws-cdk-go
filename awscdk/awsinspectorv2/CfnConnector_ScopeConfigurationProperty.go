package awsinspectorv2


// Defines the scope of cloud resources to monitor for a specific resource type.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   scopeConfigurationProperty := &ScopeConfigurationProperty{
//   	ScopeType: jsii.String("scopeType"),
//
//   	// the properties below are optional
//   	ScopeValues: &[]*string{
//   		jsii.String("scopeValues"),
//   	},
//   	State: jsii.String("state"),
//   	StateReason: jsii.String("stateReason"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-connector-scopeconfiguration.html
//
type CfnConnector_ScopeConfigurationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-connector-scopeconfiguration.html#cfn-inspectorv2-connector-scopeconfiguration-scopetype
	//
	ScopeType *string `field:"required" json:"scopeType" yaml:"scopeType"`
	// List of scope identifiers.
	//
	// For Azure, subscription IDs (empty for TENANT scope). For GCP, project IDs or organization ID (empty for ORGANIZATION scope).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-connector-scopeconfiguration.html#cfn-inspectorv2-connector-scopeconfiguration-scopevalues
	//
	ScopeValues *[]*string `field:"optional" json:"scopeValues" yaml:"scopeValues"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-connector-scopeconfiguration.html#cfn-inspectorv2-connector-scopeconfiguration-state
	//
	State *string `field:"optional" json:"state" yaml:"state"`
	// Reason for the current scope state.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-inspectorv2-connector-scopeconfiguration.html#cfn-inspectorv2-connector-scopeconfiguration-statereason
	//
	StateReason *string `field:"optional" json:"stateReason" yaml:"stateReason"`
}

