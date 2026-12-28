package awscloudwatch

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscloudwatch"
)

// The CloudWatch Omni domain that a space belongs to: an account domain or an organization domain.
//
// Example:
//   var domain Domain
//
//
//   cloudwatch.NewSpace(this, jsii.String("Space"), &SpaceProps{
//   	Domain: cloudwatch.DomainIdentifier_FromDomain(domain),
//   	SpaceName: jsii.String("observability"),
//   	DataAccessRole: iam.Role_FromRoleArn(this, jsii.String("DataAccessRole"), jsii.String("arn:aws:iam::123456789012:role/MySpaceDataAccessRole")),
//   })
//
type DomainIdentifier interface {
	// The ID of the domain, the CloudFormation `DomainId` value.
	DomainId() *string
}

// The jsii proxy struct for DomainIdentifier
type jsiiProxy_DomainIdentifier struct {
	_ byte // padding
}

func (j *jsiiProxy_DomainIdentifier) DomainId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"domainId",
		&returns,
	)
	return returns
}


// An account domain: a `Domain`, a `CfnDomain`, or an imported domain.
func DomainIdentifier_FromDomain(domain interfacesawscloudwatch.IDomainRef) DomainIdentifier {
	_init_.Initialize()

	if err := validateDomainIdentifier_FromDomainParameters(domain); err != nil {
		panic(err)
	}
	var returns DomainIdentifier

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.DomainIdentifier",
		"fromDomain",
		[]interface{}{domain},
		&returns,
	)

	return returns
}

// An organization domain: a `DomainForOrganization`, a `CfnDomainForOrganization`, or a referenced organization domain.
func DomainIdentifier_FromDomainForOrganization(domain interfacesawscloudwatch.IDomainForOrganizationRef) DomainIdentifier {
	_init_.Initialize()

	if err := validateDomainIdentifier_FromDomainForOrganizationParameters(domain); err != nil {
		panic(err)
	}
	var returns DomainIdentifier

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.DomainIdentifier",
		"fromDomainForOrganization",
		[]interface{}{domain},
		&returns,
	)

	return returns
}

// A domain by ID, for example a domain defined in another app or created in the console.
func DomainIdentifier_FromDomainId(domainId *string) DomainIdentifier {
	_init_.Initialize()

	if err := validateDomainIdentifier_FromDomainIdParameters(domainId); err != nil {
		panic(err)
	}
	var returns DomainIdentifier

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.DomainIdentifier",
		"fromDomainId",
		[]interface{}{domainId},
		&returns,
	)

	return returns
}

