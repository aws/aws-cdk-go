package awsassurance

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnEnvironmentPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnEnvironmentMixinProps := &CfnEnvironmentMixinProps{
//   	Description: jsii.String("description"),
//   	DomainPrefix: jsii.String("domainPrefix"),
//   	EnvironmentName: jsii.String("environmentName"),
//   	EnvironmentScope: jsii.String("environmentScope"),
//   	IdentityStore: &IdentityStoreProperty{
//   		ApplicationArn: jsii.String("applicationArn"),
//   		IdentityCenterRole: jsii.String("identityCenterRole"),
//   		InstanceArn: jsii.String("instanceArn"),
//   		Region: jsii.String("region"),
//   	},
//   	KmsKeyArn: jsii.String("kmsKeyArn"),
//   	OperatorRole: jsii.String("operatorRole"),
//   	OrganizationalUnitIds: &[]*string{
//   		jsii.String("organizationalUnitIds"),
//   	},
//   	Regions: &[]*string{
//   		jsii.String("regions"),
//   	},
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-assurance-environment.html
//
type CfnEnvironmentMixinProps struct {
	// Human-readable description of the environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-assurance-environment.html#cfn-assurance-environment-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Domain prefix for the environment portal URL.
	//
	// Must start with a lowercase letter, contain only lowercase letters, digits, and hyphens, and end with a lowercase letter or digit.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-assurance-environment.html#cfn-assurance-environment-domainprefix
	//
	DomainPrefix *string `field:"optional" json:"domainPrefix" yaml:"domainPrefix"`
	// The name of the environment.
	//
	// Constrained to alphanumeric characters, dots, underscores, and hyphens.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-assurance-environment.html#cfn-assurance-environment-environmentname
	//
	EnvironmentName *string `field:"optional" json:"environmentName" yaml:"environmentName"`
	// The set of AWS accounts the environment evaluates.
	//
	// ORGANIZATION evaluates the member accounts of the caller's AWS Organization and is created in the organization's management account; SINGLE_ACCOUNT evaluates only the caller's account. Defaults to SINGLE_ACCOUNT.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-assurance-environment.html#cfn-assurance-environment-environmentscope
	//
	EnvironmentScope *string `field:"optional" json:"environmentScope" yaml:"environmentScope"`
	// Identity store configuration for the environment.
	//
	// AWS Assurance creates and manages the IAM Identity Center application on the customer's behalf.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-assurance-environment.html#cfn-assurance-environment-identitystore
	//
	IdentityStore interface{} `field:"optional" json:"identityStore" yaml:"identityStore"`
	// ARN of a customer-managed KMS key for evidence encryption.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-assurance-environment.html#cfn-assurance-environment-kmskeyarn
	//
	KmsKeyArn *string `field:"optional" json:"kmsKeyArn" yaml:"kmsKeyArn"`
	// ARN of the IAM operator role used by AWS Assurance.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-assurance-environment.html#cfn-assurance-environment-operatorrole
	//
	OperatorRole *string `field:"optional" json:"operatorRole" yaml:"operatorRole"`
	// Organizational units that narrow an organization environment's scope.
	//
	// Omit to evaluate the entire organization.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-assurance-environment.html#cfn-assurance-environment-organizationalunitids
	//
	OrganizationalUnitIds *[]*string `field:"optional" json:"organizationalUnitIds" yaml:"organizationalUnitIds"`
	// List of AWS regions in scope for evaluation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-assurance-environment.html#cfn-assurance-environment-regions
	//
	Regions *[]*string `field:"optional" json:"regions" yaml:"regions"`
	// The tags associated with the environment.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-assurance-environment.html#cfn-assurance-environment-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

