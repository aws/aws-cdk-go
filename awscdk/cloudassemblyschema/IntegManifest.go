package cloudassemblyschema


// Definitions for the integration testing manifest.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   integManifest := &IntegManifest{
//   	TestCases: map[string]TestCase{
//   		"testCasesKey": &TestCase{
//   			Stacks: &[]*string{
//   				jsii.String("stacks"),
//   			},
//
//   			// the properties below are optional
//   			AllowDeleteFailures: jsii.Boolean(false),
//   			AllowDestroy: &[]*string{
//   				jsii.String("allowDestroy"),
//   			},
//   			AssertionStack: jsii.String("assertionStack"),
//   			AssertionStackName: jsii.String("assertionStackName"),
//   			CdkCommandOptions: &CdkCommands{
//   				Deploy: &DeployCommand{
//   					Args: &DeployOptions{
//   						All: jsii.Boolean(false),
//   						App: jsii.String("app"),
//   						AssetMetadata: jsii.Boolean(false),
//   						CaBundlePath: jsii.String("caBundlePath"),
//   						ChangeSetName: jsii.String("changeSetName"),
//   						Ci: jsii.Boolean(false),
//   						Color: jsii.Boolean(false),
//   						Concurrency: jsii.Number(123),
//   						Context: map[string]*string{
//   							"contextKey": jsii.String("context"),
//   						},
//   						Debug: jsii.Boolean(false),
//   						Ec2Creds: jsii.Boolean(false),
//   						Exclusively: jsii.Boolean(false),
//   						Execute: jsii.Boolean(false),
//   						Force: jsii.Boolean(false),
//   						IgnoreErrors: jsii.Boolean(false),
//   						Json: jsii.Boolean(false),
//   						Lookups: jsii.Boolean(false),
//   						Notices: jsii.Boolean(false),
//   						NotificationArns: &[]*string{
//   							jsii.String("notificationArns"),
//   						},
//   						Output: jsii.String("output"),
//   						OutputsFile: jsii.String("outputsFile"),
//   						Parameters: map[string]*string{
//   							"parametersKey": jsii.String("parameters"),
//   						},
//   						PathMetadata: jsii.Boolean(false),
//   						Profile: jsii.String("profile"),
//   						Proxy: jsii.String("proxy"),
//   						RequireApproval: awscdk.Cloud_assembly_schema.RequireApproval_NEVER,
//   						ReuseAssets: &[]*string{
//   							jsii.String("reuseAssets"),
//   						},
//   						RoleArn: jsii.String("roleArn"),
//   						Rollback: jsii.Boolean(false),
//   						Stacks: &[]*string{
//   							jsii.String("stacks"),
//   						},
//   						Staging: jsii.Boolean(false),
//   						Strict: jsii.Boolean(false),
//   						ToolkitStackName: jsii.String("toolkitStackName"),
//   						Trace: jsii.Boolean(false),
//   						UsePreviousParameters: jsii.Boolean(false),
//   						Verbose: jsii.Boolean(false),
//   						VersionReporting: jsii.Boolean(false),
//   					},
//   					Enabled: jsii.Boolean(false),
//   					ExpectedMessage: jsii.String("expectedMessage"),
//   					ExpectError: jsii.Boolean(false),
//   				},
//   				Destroy: &DestroyCommand{
//   					Args: &DestroyOptions{
//   						All: jsii.Boolean(false),
//   						App: jsii.String("app"),
//   						AssetMetadata: jsii.Boolean(false),
//   						CaBundlePath: jsii.String("caBundlePath"),
//   						Color: jsii.Boolean(false),
//   						Context: map[string]*string{
//   							"contextKey": jsii.String("context"),
//   						},
//   						Debug: jsii.Boolean(false),
//   						Ec2Creds: jsii.Boolean(false),
//   						Exclusively: jsii.Boolean(false),
//   						Force: jsii.Boolean(false),
//   						IgnoreErrors: jsii.Boolean(false),
//   						Json: jsii.Boolean(false),
//   						Lookups: jsii.Boolean(false),
//   						Notices: jsii.Boolean(false),
//   						Output: jsii.String("output"),
//   						PathMetadata: jsii.Boolean(false),
//   						Profile: jsii.String("profile"),
//   						Proxy: jsii.String("proxy"),
//   						RoleArn: jsii.String("roleArn"),
//   						Stacks: &[]*string{
//   							jsii.String("stacks"),
//   						},
//   						Staging: jsii.Boolean(false),
//   						Strict: jsii.Boolean(false),
//   						Trace: jsii.Boolean(false),
//   						Verbose: jsii.Boolean(false),
//   						VersionReporting: jsii.Boolean(false),
//   					},
//   					Enabled: jsii.Boolean(false),
//   					ExpectedMessage: jsii.String("expectedMessage"),
//   					ExpectError: jsii.Boolean(false),
//   				},
//   			},
//   			DiffAssets: jsii.Boolean(false),
//   			Hooks: &Hooks{
//   				PostDeploy: &[]*string{
//   					jsii.String("postDeploy"),
//   				},
//   				PostDestroy: &[]*string{
//   					jsii.String("postDestroy"),
//   				},
//   				PreDeploy: &[]*string{
//   					jsii.String("preDeploy"),
//   				},
//   				PreDestroy: &[]*string{
//   					jsii.String("preDestroy"),
//   				},
//   			},
//   			Regions: &[]*string{
//   				jsii.String("regions"),
//   			},
//   			StackUpdateWorkflow: jsii.Boolean(false),
//   		},
//   	},
//   	Version: jsii.String("version"),
//
//   	// the properties below are optional
//   	EnableLookups: jsii.Boolean(false),
//   	SynthContext: map[string]*string{
//   		"synthContextKey": jsii.String("synthContext"),
//   	},
//   }
//
type IntegManifest struct {
	// test cases.
	TestCases *map[string]*TestCase `field:"required" json:"testCases" yaml:"testCases"`
	// Version of the manifest.
	Version *string `field:"required" json:"version" yaml:"version"`
	// Enable lookups for this test.
	//
	// If lookups are enabled
	// then `stackUpdateWorkflow` must be set to false.
	// Lookups should only be enabled when you are explicitly testing
	// lookups.
	// Default: false.
	//
	EnableLookups *bool `field:"optional" json:"enableLookups" yaml:"enableLookups"`
	// Additional context to use when performing a synth.
	//
	// Any context provided here will override
	// any default context.
	// Default: - no additional context.
	//
	SynthContext *map[string]*string `field:"optional" json:"synthContext" yaml:"synthContext"`
}

