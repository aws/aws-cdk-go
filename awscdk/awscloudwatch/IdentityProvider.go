package awscloudwatch

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"
)

// How users sign in to a CloudWatch Omni domain.
//
// Example:
//   domain := cloudwatch.NewDomain(this, jsii.String("Domain"), &DomainProps{
//   	DomainName: jsii.String("observability"),
//   	IdentityProviders: &[]IdentityProvider{
//   		cloudwatch.IdentityProvider_IAM(),
//   	},
//   	Tags: map[string]*string{
//   		"Team": jsii.String("observability"),
//   	},
//   })
//
//   // The ID-based URL of the domain
//   awscdk.NewCfnOutput(this, jsii.String("DomainUrl"), &CfnOutputProps{
//   	Value: domain.DomainEndpointUrl,
//   })
//
type IdentityProvider interface {
	// The CloudFormation `IdentityProviders` value.
	Value() *string
}

// The jsii proxy struct for IdentityProvider
type jsiiProxy_IdentityProvider struct {
	_ byte // padding
}

func (j *jsiiProxy_IdentityProvider) Value() *string {
	var returns *string
	_jsii_.Get(
		j,
		"value",
		&returns,
	)
	return returns
}


// An identity provider without a static member, for providers the service adds later.
func IdentityProvider_Of(value *string) IdentityProvider {
	_init_.Initialize()

	if err := validateIdentityProvider_OfParameters(value); err != nil {
		panic(err)
	}
	var returns IdentityProvider

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.IdentityProvider",
		"of",
		[]interface{}{value},
		&returns,
	)

	return returns
}

func IdentityProvider_IAM() IdentityProvider {
	_init_.Initialize()
	var returns IdentityProvider
	_jsii_.StaticGet(
		"aws-cdk-lib.aws_cloudwatch.IdentityProvider",
		"IAM",
		&returns,
	)
	return returns
}

func IdentityProvider_IDC() IdentityProvider {
	_init_.Initialize()
	var returns IdentityProvider
	_jsii_.StaticGet(
		"aws-cdk-lib.aws_cloudwatch.IdentityProvider",
		"IDC",
		&returns,
	)
	return returns
}

