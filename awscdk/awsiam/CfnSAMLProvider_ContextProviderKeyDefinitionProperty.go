package awsiam


// A source-to-target key mapping for the context provider.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   contextProviderKeyDefinitionProperty := &ContextProviderKeyDefinitionProperty{
//   	SourceKey: jsii.String("sourceKey"),
//
//   	// the properties below are optional
//   	TargetKey: jsii.String("targetKey"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-iam-samlprovider-contextproviderkeydefinition.html
//
type CfnSAMLProvider_ContextProviderKeyDefinitionProperty struct {
	// The source key in the identity provider assertion.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-iam-samlprovider-contextproviderkeydefinition.html#cfn-iam-samlprovider-contextproviderkeydefinition-sourcekey
	//
	SourceKey *string `field:"required" json:"sourceKey" yaml:"sourceKey"`
	// The target key to map the source key to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-iam-samlprovider-contextproviderkeydefinition.html#cfn-iam-samlprovider-contextproviderkeydefinition-targetkey
	//
	TargetKey *string `field:"optional" json:"targetKey" yaml:"targetKey"`
}

