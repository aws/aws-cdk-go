package awscdk


// Information about a single stack template that is being validated.
//
// Note that this type is called `PolicyValidationStack`, but doesn't
// necessarily represent an actual CloudFormation stack. It can also represent a
// Nested Stack, a StackSet Stack, or a Service Catalog Product. It would
// have been more accurate to name it `ValidatableTemplate` instead.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   policyValidationStack := &PolicyValidationStack{
//   	StackConstructPath: jsii.String("stackConstructPath"),
//   	TemplatePath: jsii.String("templatePath"),
//
//   	// the properties below are optional
//   	AccountId: jsii.String("accountId"),
//   	Region: jsii.String("region"),
//   }
//
type PolicyValidationStack struct {
	// The construct path of the construct producing this template.
	StackConstructPath *string `field:"required" json:"stackConstructPath" yaml:"stackConstructPath"`
	// The path to the template file on disk.
	//
	// Should be absolute.
	TemplatePath *string `field:"required" json:"templatePath" yaml:"templatePath"`
	// The account ID in which this template will be deployed, if known.
	//
	// If the account ID is not known, the validator will have to assume
	// this template could be deployed in any account.
	// Default: - the account ID is unknown.
	//
	AccountId *string `field:"optional" json:"accountId" yaml:"accountId"`
	// The region in which this template will be deployed, if known.
	//
	// If the region is not known, the validator will have to assume
	// this template could be deployed in any region.
	// Default: - the region is unknown.
	//
	Region *string `field:"optional" json:"region" yaml:"region"`
}

