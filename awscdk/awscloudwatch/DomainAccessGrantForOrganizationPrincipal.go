package awscloudwatch

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsiam"
)

// Who receives administrative access to a CloudWatch Omni organization domain through an organization access grant.
//
// Example:
//   orgDomain := cloudwatch.NewDomainForOrganization(this, jsii.String("OrgDomain"), &DomainForOrganizationProps{
//   	DomainName: jsii.String("org-observability"),
//   	IdentityProviders: &[]IdentityProvider{
//   		cloudwatch.IdentityProvider_IDC(),
//   	},
//   	IdentityCenterInstance: cloudwatch.IdentityCenterInstance_FromInstanceArn(jsii.String("arn:aws:sso:::instance/ssoins-1a2b3c4d5e6f7a8b")),
//   })
//
//   orgDomain.addAccessGrant(jsii.String("PlatformAdmins"), &DomainAccessGrantForOrganizationOptions{
//   	AccessGrantName: jsii.String("platform-admins"),
//   	Principal: cloudwatch.DomainAccessGrantForOrganizationPrincipal_IdentityCenterGroup(jsii.String("a1b2c3d4-e5f6-7a8b-9c0d-e1f2a3b4c5d6")),
//   })
//
type DomainAccessGrantForOrganizationPrincipal interface {
	// The attributes that the CloudFormation `PrincipalAttributes` value is rendered from.
	//
	// Only set for an Identity Center user.
	PrincipalAttributes() *map[string]*string
	// The CloudFormation `PrincipalId` value.
	//
	// Undefined for an Identity Center user selected by attributes only.
	PrincipalId() *string
	// The CloudFormation `PrincipalType` value.
	PrincipalType() *string
}

// The jsii proxy struct for DomainAccessGrantForOrganizationPrincipal
type jsiiProxy_DomainAccessGrantForOrganizationPrincipal struct {
	_ byte // padding
}

func (j *jsiiProxy_DomainAccessGrantForOrganizationPrincipal) PrincipalAttributes() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"principalAttributes",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DomainAccessGrantForOrganizationPrincipal) PrincipalId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"principalId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_DomainAccessGrantForOrganizationPrincipal) PrincipalType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"principalType",
		&returns,
	)
	return returns
}


// The root of the account that the grant is deployed in, which is the management account.
//
// Sends the root ARN.
func DomainAccessGrantForOrganizationPrincipal_AccountRoot() DomainAccessGrantForOrganizationPrincipal {
	_init_.Initialize()

	var returns DomainAccessGrantForOrganizationPrincipal

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.DomainAccessGrantForOrganizationPrincipal",
		"accountRoot",
		nil, // no parameters
		&returns,
	)

	return returns
}

// An IAM role in the management account or a delegated administrator account.
//
// Sends the role ARN.
func DomainAccessGrantForOrganizationPrincipal_IamRole(role interfacesawsiam.IRoleRef) DomainAccessGrantForOrganizationPrincipal {
	_init_.Initialize()

	if err := validateDomainAccessGrantForOrganizationPrincipal_IamRoleParameters(role); err != nil {
		panic(err)
	}
	var returns DomainAccessGrantForOrganizationPrincipal

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.DomainAccessGrantForOrganizationPrincipal",
		"iamRole",
		[]interface{}{role},
		&returns,
	)

	return returns
}

// An IAM user in the management account or a delegated administrator account.
//
// Sends the user ARN.
func DomainAccessGrantForOrganizationPrincipal_IamUser(user interfacesawsiam.IUserRef) DomainAccessGrantForOrganizationPrincipal {
	_init_.Initialize()

	if err := validateDomainAccessGrantForOrganizationPrincipal_IamUserParameters(user); err != nil {
		panic(err)
	}
	var returns DomainAccessGrantForOrganizationPrincipal

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.DomainAccessGrantForOrganizationPrincipal",
		"iamUser",
		[]interface{}{user},
		&returns,
	)

	return returns
}

// An IAM Identity Center group, by its Identity Store group ID.
func DomainAccessGrantForOrganizationPrincipal_IdentityCenterGroup(groupId *string) DomainAccessGrantForOrganizationPrincipal {
	_init_.Initialize()

	if err := validateDomainAccessGrantForOrganizationPrincipal_IdentityCenterGroupParameters(groupId); err != nil {
		panic(err)
	}
	var returns DomainAccessGrantForOrganizationPrincipal

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.DomainAccessGrantForOrganizationPrincipal",
		"identityCenterGroup",
		[]interface{}{groupId},
		&returns,
	)

	return returns
}

// An IAM Identity Center user, by user ID, by user attributes, or both.
//
// With attributes and no user ID, the grant applies to every Identity Center user who matches all
// the attributes, including users added later. With both, it applies to that user while the user
// matches the attributes.
func DomainAccessGrantForOrganizationPrincipal_IdentityCenterUser(options *IdentityCenterUserPrincipalOptions) DomainAccessGrantForOrganizationPrincipal {
	_init_.Initialize()

	if err := validateDomainAccessGrantForOrganizationPrincipal_IdentityCenterUserParameters(options); err != nil {
		panic(err)
	}
	var returns DomainAccessGrantForOrganizationPrincipal

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.DomainAccessGrantForOrganizationPrincipal",
		"identityCenterUser",
		[]interface{}{options},
		&returns,
	)

	return returns
}

// A principal type without a dedicated factory, for types the service adds later.
func DomainAccessGrantForOrganizationPrincipal_Of(principalType *string, principalId *string) DomainAccessGrantForOrganizationPrincipal {
	_init_.Initialize()

	if err := validateDomainAccessGrantForOrganizationPrincipal_OfParameters(principalType, principalId); err != nil {
		panic(err)
	}
	var returns DomainAccessGrantForOrganizationPrincipal

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.DomainAccessGrantForOrganizationPrincipal",
		"of",
		[]interface{}{principalType, principalId},
		&returns,
	)

	return returns
}

