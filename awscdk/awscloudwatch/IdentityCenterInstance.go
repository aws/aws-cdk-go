package awscloudwatch

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawssso"
)

// The IAM Identity Center instance that a CloudWatch Omni domain uses for sign-in.
//
// Example:
//   cloudwatch.NewDomain(this, jsii.String("Domain"), &DomainProps{
//   	DomainName: jsii.String("observability"),
//   	IdentityProviders: &[]IdentityProvider{
//   		cloudwatch.IdentityProvider_IDC(),
//   		cloudwatch.IdentityProvider_IAM(),
//   	},
//   	IdentityCenterInstance: cloudwatch.IdentityCenterInstance_FromInstanceArn(jsii.String("arn:aws:sso:::instance/ssoins-1a2b3c4d5e6f7a8b")),
//   })
//
type IdentityCenterInstance interface {
	// The ARN of the instance.
	InstanceArn() *string
}

// The jsii proxy struct for IdentityCenterInstance
type jsiiProxy_IdentityCenterInstance struct {
	_ byte // padding
}

func (j *jsiiProxy_IdentityCenterInstance) InstanceArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"instanceArn",
		&returns,
	)
	return returns
}


func NewIdentityCenterInstance_Override(i IdentityCenterInstance) {
	_init_.Initialize()

	_jsii_.Create(
		"aws-cdk-lib.aws_cloudwatch.IdentityCenterInstance",
		nil, // no parameters
		i,
	)
}

// An Identity Center instance given by a reference, such as an L1 `CfnInstance`.
func IdentityCenterInstance_FromInstance(instance interfacesawssso.IInstanceRef) IdentityCenterInstance {
	_init_.Initialize()

	if err := validateIdentityCenterInstance_FromInstanceParameters(instance); err != nil {
		panic(err)
	}
	var returns IdentityCenterInstance

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.IdentityCenterInstance",
		"fromInstance",
		[]interface{}{instance},
		&returns,
	)

	return returns
}

// An Identity Center instance given by its ARN.
func IdentityCenterInstance_FromInstanceArn(instanceArn *string) IdentityCenterInstance {
	_init_.Initialize()

	if err := validateIdentityCenterInstance_FromInstanceArnParameters(instanceArn); err != nil {
		panic(err)
	}
	var returns IdentityCenterInstance

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.IdentityCenterInstance",
		"fromInstanceArn",
		[]interface{}{instanceArn},
		&returns,
	)

	return returns
}

