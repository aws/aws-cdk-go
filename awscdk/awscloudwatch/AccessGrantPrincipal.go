package awscloudwatch

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscloudwatch"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsiam"
)

// Who receives access through a CloudWatch Omni access grant.
//
// Example:
//   var space Space
//   var responders IRole
//
//
//   // Posts only to the Slack channels oncall-alerts and sre
//   cloudwatch.NewAccessGrant(this, jsii.String("SlackResponders"), &AccessGrantProps{
//   	Space: Space,
//   	Principal: cloudwatch.AccessGrantPrincipal_IamRole(responders),
//   	Permission: cloudwatch.AccessGrantPermission_Custom([]ScopedAction{
//   		&ScopedAction{
//   			Actions: &[]*string{
//   				jsii.String("cloudwatch:InvokeIntegration"),
//   			},
//   			ContextConditions: map[string][]*string{
//   				"channelNames": []*string{
//   					jsii.String("oncall-alerts"),
//   					jsii.String("sre"),
//   				},
//   			},
//   		},
//   	}),
//   })
//
type AccessGrantPrincipal interface {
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

// The jsii proxy struct for AccessGrantPrincipal
type jsiiProxy_AccessGrantPrincipal struct {
	_ byte // padding
}

func (j *jsiiProxy_AccessGrantPrincipal) PrincipalAttributes() *map[string]*string {
	var returns *map[string]*string
	_jsii_.Get(
		j,
		"principalAttributes",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccessGrantPrincipal) PrincipalId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"principalId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccessGrantPrincipal) PrincipalType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"principalType",
		&returns,
	)
	return returns
}


// An access profile in the same space. Sends the profile ID.
//
// An access profile cannot receive `AccessGrantPermission.SPACE_ADMIN`.
func AccessGrantPrincipal_AccessProfile(profile interfacesawscloudwatch.IAccessProfileRef) AccessGrantPrincipal {
	_init_.Initialize()

	if err := validateAccessGrantPrincipal_AccessProfileParameters(profile); err != nil {
		panic(err)
	}
	var returns AccessGrantPrincipal

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.AccessGrantPrincipal",
		"accessProfile",
		[]interface{}{profile},
		&returns,
	)

	return returns
}

// The root of the account that the grant is deployed in, which is the space's account.
//
// Sends the root ARN.
func AccessGrantPrincipal_AccountRoot() AccessGrantPrincipal {
	_init_.Initialize()

	var returns AccessGrantPrincipal

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.AccessGrantPrincipal",
		"accountRoot",
		nil, // no parameters
		&returns,
	)

	return returns
}

// Every alert in the space. Sends `PrincipalType` `ALERT` and `PrincipalId` `ALL`.
//
// Accepts only `AccessGrantPermission.assumeAccessProfile()`.
func AccessGrantPrincipal_AllAlerts() AccessGrantPrincipal {
	_init_.Initialize()

	var returns AccessGrantPrincipal

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.AccessGrantPrincipal",
		"allAlerts",
		nil, // no parameters
		&returns,
	)

	return returns
}

// An IAM role in the space's account.
//
// Sends the role ARN.
func AccessGrantPrincipal_IamRole(role interfacesawsiam.IRoleRef) AccessGrantPrincipal {
	_init_.Initialize()

	if err := validateAccessGrantPrincipal_IamRoleParameters(role); err != nil {
		panic(err)
	}
	var returns AccessGrantPrincipal

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.AccessGrantPrincipal",
		"iamRole",
		[]interface{}{role},
		&returns,
	)

	return returns
}

// An IAM user in the space's account.
//
// Sends the user ARN.
func AccessGrantPrincipal_IamUser(user interfacesawsiam.IUserRef) AccessGrantPrincipal {
	_init_.Initialize()

	if err := validateAccessGrantPrincipal_IamUserParameters(user); err != nil {
		panic(err)
	}
	var returns AccessGrantPrincipal

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.AccessGrantPrincipal",
		"iamUser",
		[]interface{}{user},
		&returns,
	)

	return returns
}

// An IAM Identity Center group, by its Identity Store group ID.
func AccessGrantPrincipal_IdentityCenterGroup(groupId *string) AccessGrantPrincipal {
	_init_.Initialize()

	if err := validateAccessGrantPrincipal_IdentityCenterGroupParameters(groupId); err != nil {
		panic(err)
	}
	var returns AccessGrantPrincipal

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.AccessGrantPrincipal",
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
func AccessGrantPrincipal_IdentityCenterUser(options *IdentityCenterUserPrincipalOptions) AccessGrantPrincipal {
	_init_.Initialize()

	if err := validateAccessGrantPrincipal_IdentityCenterUserParameters(options); err != nil {
		panic(err)
	}
	var returns AccessGrantPrincipal

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.AccessGrantPrincipal",
		"identityCenterUser",
		[]interface{}{options},
		&returns,
	)

	return returns
}

// Any principal type the service accepts, for principals without a dedicated factory, such as a single alert (`ALERT` with the alert's name).
func AccessGrantPrincipal_Of(principalType *string, principalId *string) AccessGrantPrincipal {
	_init_.Initialize()

	if err := validateAccessGrantPrincipal_OfParameters(principalType, principalId); err != nil {
		panic(err)
	}
	var returns AccessGrantPrincipal

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.AccessGrantPrincipal",
		"of",
		[]interface{}{principalType, principalId},
		&returns,
	)

	return returns
}

