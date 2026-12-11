package awscdkservicecatalogappregistryalpha

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkservicecatalogappregistryalpha/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkservicecatalogappregistryalpha/v2/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// An AppRegistry construct to automatically create an application with the given name and description.
//
// The application name must be unique at the account level per region and it's immutable.
// This construct will automatically associate all stacks in the given scope, however
// in case of a `Pipeline` stack, stage underneath the pipeline will not automatically be associated and
// needs to be associated separately.
//
// If cross account stack is detected and `associateCrossAccountStacks` in `TargetApplicationOptions` is `true`,
// then the application will automatically be shared with the consumer accounts to allow associations.
// Otherwise, the application will not be shared.
// Cross account feature will only work for non environment agnostic stacks.
//
// Example:
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//
//   app := awscdk.NewApp()
//
//   associatedApp := appreg.NewApplicationAssociator(app, jsii.String("AssociatedApplication"), &ApplicationAssociatorProps{
//   	Applications: &[]TargetApplication{
//   		appreg.TargetApplication_CreateApplicationStack(&CreateTargetApplicationOptions{
//   			ApplicationName: jsii.String("MyAssociatedApplication"),
//   			// 'Application containing stacks deployed via CDK.' is the default
//   			ApplicationDescription: jsii.String("Associated Application description"),
//   			StackName: jsii.String("MyAssociatedApplicationStack"),
//   			// AWS Account and Region that are implied by the current CLI configuration is the default
//   			Env: &Environment{
//   				Account: jsii.String("123456789012"),
//   				Region: jsii.String("us-east-1"),
//   			},
//   		}),
//   	},
//   })
//
//   // Associate application to the attribute group.
//   associatedApp.appRegistryApplication.AddAttributeGroup(jsii.String("MyAttributeGroup"), &AttributeGroupAssociationProps{
//   	AttributeGroupName: jsii.String("MyAttributeGroupName"),
//   	Description: jsii.String("Test attribute group"),
//   	Attributes: map[string]interface{}{
//   	},
//   })
//
// Experimental.
type ApplicationAssociator interface {
	constructs.Construct
	// Get the AppRegistry application.
	// Experimental.
	AppRegistryApplication() IApplication
	// The tree node.
	// Experimental.
	Node() constructs.Node
	// Associate this application with the given stage.
	// Experimental.
	AssociateStage(stage awscdk.Stage) awscdk.Stage
	// Validates if a stage is already associated to the application.
	// Experimental.
	IsStageAssociated(stage awscdk.Stage) *bool
	// Returns a string representation of this construct.
	// Experimental.
	ToString() *string
	// Applies one or more mixins to this construct.
	//
	// Mixins are applied in order. The list of constructs is captured at the
	// start of the call, so constructs added by a mixin will not be visited.
	// Use multiple `with()` calls if subsequent mixins should apply to added
	// constructs.
	//
	// Returns: This construct for chaining.
	// Experimental.
	With(mixins ...constructs.IMixin) constructs.IConstruct
}

// The jsii proxy struct for ApplicationAssociator
type jsiiProxy_ApplicationAssociator struct {
	internal.Type__constructsConstruct
}

func (j *jsiiProxy_ApplicationAssociator) AppRegistryApplication() IApplication {
	var returns IApplication
	_jsii_.Get(
		j,
		"appRegistryApplication",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ApplicationAssociator) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}


// Experimental.
func NewApplicationAssociator(scope awscdk.App, id *string, props *ApplicationAssociatorProps) ApplicationAssociator {
	_init_.Initialize()

	if err := validateNewApplicationAssociatorParameters(scope, id, props); err != nil {
		panic(err)
	}
	j := jsiiProxy_ApplicationAssociator{}

	_jsii_.Create(
		"@aws-cdk/aws-servicecatalogappregistry-alpha.ApplicationAssociator",
		[]interface{}{scope, id, props},
		&j,
	)

	return &j
}

// Experimental.
func NewApplicationAssociator_Override(a ApplicationAssociator, scope awscdk.App, id *string, props *ApplicationAssociatorProps) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/aws-servicecatalogappregistry-alpha.ApplicationAssociator",
		[]interface{}{scope, id, props},
		a,
	)
}

// Checks if `x` is a construct.
//
// Use this method instead of `instanceof` to properly detect `Construct`
// instances, even when the construct library is symlinked.
//
// Explanation: in JavaScript, multiple copies of the `constructs` library on
// disk are seen as independent, completely different libraries. As a
// consequence, the class `Construct` in each copy of the `constructs` library
// is seen as a different class, and an instance of one class will not test as
// `instanceof` the other class. `npm install` will not create installations
// like this, but users may manually symlink construct libraries together or
// use a monorepo tool: in those cases, multiple copies of the `constructs`
// library can be accidentally installed, and `instanceof` will behave
// unpredictably. It is safest to avoid using `instanceof`, and using
// this type-testing method instead.
//
// Returns: true if `x` is an object created from a class which extends `Construct`.
// Experimental.
func ApplicationAssociator_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateApplicationAssociator_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/aws-servicecatalogappregistry-alpha.ApplicationAssociator",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ApplicationAssociator) AssociateStage(stage awscdk.Stage) awscdk.Stage {
	if err := a.validateAssociateStageParameters(stage); err != nil {
		panic(err)
	}
	var returns awscdk.Stage

	_jsii_.Invoke(
		a,
		"associateStage",
		[]interface{}{stage},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ApplicationAssociator) IsStageAssociated(stage awscdk.Stage) *bool {
	if err := a.validateIsStageAssociatedParameters(stage); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		a,
		"isStageAssociated",
		[]interface{}{stage},
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ApplicationAssociator) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		a,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (a *jsiiProxy_ApplicationAssociator) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		a,
		"with",
		args,
		&returns,
	)

	return returns
}

