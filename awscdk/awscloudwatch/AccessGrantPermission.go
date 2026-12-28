package awscloudwatch

import (
	_init_ "github.com/aws/aws-cdk-go/awscdk/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscloudwatch"
)

// What a principal can do in a CloudWatch Omni space.
//
// Renders an access grant's `Permission` and `ScopedActions`.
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
type AccessGrantPermission interface {
	// The CloudFormation `Permission` value.
	Permission() *string
	// The scoped actions that the CloudFormation `ScopedActions` value is rendered from.
	ScopedActions() *[]*ScopedAction
	// The same built-in level, with the given actions limited to resources or context conditions.
	//
	// Each scoped action narrows only the actions it names, and each action must belong to the
	// level; the principal keeps every other action of the level. To allow only the listed actions,
	// use `AccessGrantPermission.custom()` instead.
	WithActionScopes(scopedActions *[]*ScopedAction) AccessGrantPermission
}

// The jsii proxy struct for AccessGrantPermission
type jsiiProxy_AccessGrantPermission struct {
	_ byte // padding
}

func (j *jsiiProxy_AccessGrantPermission) Permission() *string {
	var returns *string
	_jsii_.Get(
		j,
		"permission",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_AccessGrantPermission) ScopedActions() *[]*ScopedAction {
	var returns *[]*ScopedAction
	_jsii_.Get(
		j,
		"scopedActions",
		&returns,
	)
	return returns
}


// Lets the principal run as the given access profile.
//
// Renders `CUSTOM` with the action `cloudwatch:AssumeAccessProfile` on resource type
// `AccessProfile`, limited to the profile's ARN. The only permission that
// `AccessGrantPrincipal.allAlerts()` accepts.
func AccessGrantPermission_AssumeAccessProfile(profile interfacesawscloudwatch.IAccessProfileRef) AccessGrantPermission {
	_init_.Initialize()

	if err := validateAccessGrantPermission_AssumeAccessProfileParameters(profile); err != nil {
		panic(err)
	}
	var returns AccessGrantPermission

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.AccessGrantPermission",
		"assumeAccessProfile",
		[]interface{}{profile},
		&returns,
	)

	return returns
}

// Exactly the given actions, and nothing else.
func AccessGrantPermission_Custom(scopedActions *[]*ScopedAction) AccessGrantPermission {
	_init_.Initialize()

	if err := validateAccessGrantPermission_CustomParameters(scopedActions); err != nil {
		panic(err)
	}
	var returns AccessGrantPermission

	_jsii_.StaticInvoke(
		"aws-cdk-lib.aws_cloudwatch.AccessGrantPermission",
		"custom",
		[]interface{}{scopedActions},
		&returns,
	)

	return returns
}

func AccessGrantPermission_READ() AccessGrantPermission {
	_init_.Initialize()
	var returns AccessGrantPermission
	_jsii_.StaticGet(
		"aws-cdk-lib.aws_cloudwatch.AccessGrantPermission",
		"READ",
		&returns,
	)
	return returns
}

func AccessGrantPermission_READ_WRITE_DELETE() AccessGrantPermission {
	_init_.Initialize()
	var returns AccessGrantPermission
	_jsii_.StaticGet(
		"aws-cdk-lib.aws_cloudwatch.AccessGrantPermission",
		"READ_WRITE_DELETE",
		&returns,
	)
	return returns
}

func AccessGrantPermission_SPACE_ADMIN() AccessGrantPermission {
	_init_.Initialize()
	var returns AccessGrantPermission
	_jsii_.StaticGet(
		"aws-cdk-lib.aws_cloudwatch.AccessGrantPermission",
		"SPACE_ADMIN",
		&returns,
	)
	return returns
}

func (a *jsiiProxy_AccessGrantPermission) WithActionScopes(scopedActions *[]*ScopedAction) AccessGrantPermission {
	if err := a.validateWithActionScopesParameters(scopedActions); err != nil {
		panic(err)
	}
	var returns AccessGrantPermission

	_jsii_.Invoke(
		a,
		"withActionScopes",
		[]interface{}{scopedActions},
		&returns,
	)

	return returns
}

