package awsiam


// The context provider configuration for the SAML provider (Trusted Context Injection).
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   contextProviderProperty := &ContextProviderProperty{
//   	SubjectSourceKey: jsii.String("subjectSourceKey"),
//
//   	// the properties below are optional
//   	KeyDefinitionList: &[]interface{}{
//   		&ContextProviderKeyDefinitionProperty{
//   			SourceKey: jsii.String("sourceKey"),
//
//   			// the properties below are optional
//   			TargetKey: jsii.String("targetKey"),
//   		},
//   	},
//   	SubjectTypeSourceKey: jsii.String("subjectTypeSourceKey"),
//   	SubjectTypeValue: jsii.String("subjectTypeValue"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-iam-samlprovider-contextprovider.html
//
type CfnSAMLProvider_ContextProviderProperty struct {
	// The source key from the identity provider assertion used to derive the subject.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-iam-samlprovider-contextprovider.html#cfn-iam-samlprovider-contextprovider-subjectsourcekey
	//
	SubjectSourceKey *string `field:"required" json:"subjectSourceKey" yaml:"subjectSourceKey"`
	// A list of source-to-target key mappings, up to 10.
	//
	// Order is not significant.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-iam-samlprovider-contextprovider.html#cfn-iam-samlprovider-contextprovider-keydefinitionlist
	//
	KeyDefinitionList interface{} `field:"optional" json:"keyDefinitionList" yaml:"keyDefinitionList"`
	// The source key from the identity provider assertion used to derive the subject type.
	//
	// Mutually exclusive with SubjectTypeValue.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-iam-samlprovider-contextprovider.html#cfn-iam-samlprovider-contextprovider-subjecttypesourcekey
	//
	SubjectTypeSourceKey *string `field:"optional" json:"subjectTypeSourceKey" yaml:"subjectTypeSourceKey"`
	// The static subject type value.
	//
	// Mutually exclusive with SubjectTypeSourceKey. An empty value is treated as absent.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-iam-samlprovider-contextprovider.html#cfn-iam-samlprovider-contextprovider-subjecttypevalue
	//
	SubjectTypeValue *string `field:"optional" json:"subjectTypeValue" yaml:"subjectTypeValue"`
}

