package awssecurityhub


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   gcpScopeConfigurationProperty := &GcpScopeConfigurationProperty{
//   	ScopeType: jsii.String("scopeType"),
//
//   	// the properties below are optional
//   	ScopeValues: &[]*string{
//   		jsii.String("scopeValues"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-gcpscopeconfiguration.html
//
type CfnConnector_GcpScopeConfigurationProperty struct {
	// The scope type for the GCP connector.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-gcpscopeconfiguration.html#cfn-securityhub-connector-gcpscopeconfiguration-scopetype
	//
	ScopeType *string `field:"required" json:"scopeType" yaml:"scopeType"`
	// The list of scope values for the GCP connector.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityhub-connector-gcpscopeconfiguration.html#cfn-securityhub-connector-gcpscopeconfiguration-scopevalues
	//
	ScopeValues *[]*string `field:"optional" json:"scopeValues" yaml:"scopeValues"`
}

