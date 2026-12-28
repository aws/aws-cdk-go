package awsiam


// Configuration that maps claims from an OIDC identity provider token into trusted context.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   contextProviderProperty := &ContextProviderProperty{
//   	KeyDefinitionList: &[]interface{}{
//   		&ContextProviderKeyDefinitionProperty{
//   			SourceKey: jsii.String("sourceKey"),
//   			TargetKey: jsii.String("targetKey"),
//   		},
//   	},
//   	SubjectSourceKey: jsii.String("subjectSourceKey"),
//   	SubjectTypeSourceKey: jsii.String("subjectTypeSourceKey"),
//   	SubjectTypeValue: jsii.String("subjectTypeValue"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-iam-oidcprovider-contextprovider.html
//
type CfnOIDCProviderPropsMixin_ContextProviderProperty struct {
	// The list of key definitions that map source keys from the identity provider to target context keys.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-iam-oidcprovider-contextprovider.html#cfn-iam-oidcprovider-contextprovider-keydefinitionlist
	//
	KeyDefinitionList interface{} `field:"optional" json:"keyDefinitionList" yaml:"keyDefinitionList"`
	// The source key from the identity provider token used to derive the subject.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-iam-oidcprovider-contextprovider.html#cfn-iam-oidcprovider-contextprovider-subjectsourcekey
	//
	SubjectSourceKey *string `field:"optional" json:"subjectSourceKey" yaml:"subjectSourceKey"`
	// The source key from the identity provider token used to derive the subject type.
	//
	// Mutually exclusive with SubjectTypeValue.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-iam-oidcprovider-contextprovider.html#cfn-iam-oidcprovider-contextprovider-subjecttypesourcekey
	//
	SubjectTypeSourceKey *string `field:"optional" json:"subjectTypeSourceKey" yaml:"subjectTypeSourceKey"`
	// The static subject type value.
	//
	// Mutually exclusive with SubjectTypeSourceKey. An empty value is treated as absent.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-iam-oidcprovider-contextprovider.html#cfn-iam-oidcprovider-contextprovider-subjecttypevalue
	//
	SubjectTypeValue *string `field:"optional" json:"subjectTypeValue" yaml:"subjectTypeValue"`
}

